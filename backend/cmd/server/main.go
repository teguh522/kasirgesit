package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	log "github.com/sirupsen/logrus"

	"kasirgesit/internal/applog"
	"kasirgesit/internal/audit"
	"kasirgesit/internal/config"
	"kasirgesit/internal/database"
	"kasirgesit/internal/features"
	"kasirgesit/internal/handlers"
	"kasirgesit/internal/httpx"
	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
	"kasirgesit/internal/ratelimit"
	"kasirgesit/internal/web"
)

func main() {
	// Muat backend/.env bila ada (environment yang sudah ada tidak ditimpa).
	loaded, err := config.LoadDotEnv(".env")
	if err != nil {
		log.Fatal(err)
	}
	if loaded {
		log.Info("konfigurasi dimuat dari .env")
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	closeLog, err := applog.Setup(cfg.LogFile)
	if err != nil {
		log.Fatal(err)
	}
	defer closeLog()
	middleware.TrustProxyHeaders = cfg.TrustProxy
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	auth := handlers.NewAuth(db, []byte(cfg.JWTSecret))
	auth.TrustProxy = cfg.TrustProxy
	products := &handlers.Product{DB: db}
	users := &handlers.User{DB: db}
	store := &handlers.Store{DB: db}
	syncH := &handlers.Sync{DB: db}
	reportH := &handlers.Report{DB: db}
	storesH := &handlers.Stores{DB: db}
	platform := handlers.NewPlatform(db, []byte(cfg.JWTSecret))
	platform.TrustProxy = cfg.TrustProxy

	// Tenant guard di-cache 30 detik: penangguhan tenant dan perubahan fitur berlaku paling lambat selama itu.
	guard := middleware.NewTenantGuard(db, 30*time.Second)
	platform.OnChange = guard.Invalidate
	auth.OnRevoke = guard.Invalidate
	users.OnRevoke = guard.Invalidate
	platformAuth := middleware.PlatformAuth([]byte(cfg.JWTSecret), db)
	authBase := middleware.Auth([]byte(cfg.JWTSecret))
	userLimit := middleware.RateLimitUser(ratelimit.New(cfg.RateUserBurst, cfg.RateUserPerSec))
	// authed = Auth lalu batas laju per pengguna (tahap 19).
	authed := func(next http.Handler) http.Handler { return authBase(userLimit(next)) }
	tenant := guard.Middleware
	owner := middleware.RequireRole(models.RoleOwner)
	admin := middleware.RequireRole(models.RoleOwner, models.RoleAdmin)
	staff := middleware.RequireRole(models.RoleOwner, models.RoleAdmin, models.RoleCashier)
	feature := middleware.RequireFeature

	mux := http.NewServeMux()
	handle := func(pattern string, h http.HandlerFunc, mws ...middleware.Func) {
		mux.Handle(pattern, middleware.Chain(h, mws...))
	}

	handle("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if sqlDB, err := db.DB(); err != nil || sqlDB.PingContext(ctx) != nil {
			httpx.Error(w, http.StatusServiceUnavailable, "Database tidak dapat dihubungi.")
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	handle("POST /api/auth/login", auth.Login)
	handle("POST /api/auth/switch-store", auth.SwitchStore, authed)
	activityH := &handlers.Activity{DB: db, RetentionDays: cfg.ActivityRetentionDays}
	handle("GET /api/activity-logs", activityH.List, authed, tenant, middleware.RequireRole(models.RoleOwner))
	handle("GET /api/activity-logs/export", activityH.Export, authed, tenant, middleware.RequireRole(models.RoleOwner))
	handle("POST /api/auth/change-password", auth.ChangePassword, authed, tenant)
	handle("POST /api/auth/logout-all", auth.LogoutAll, authed, tenant)
	handle("GET /api/me", auth.Me, authed, tenant)

	handle("GET /api/store", store.Get, authed, tenant, staff)
	handle("PUT /api/store", store.Update, authed, tenant, admin)

	handle("GET /api/products", products.List, authed, tenant, staff)
	handle("GET /api/products/{id}", products.Get, authed, tenant, staff)
	handle("POST /api/products", products.Create, authed, tenant, admin)
	handle("PUT /api/products/{id}", products.Update, authed, tenant, admin)
	handle("DELETE /api/products/{id}", products.Delete, authed, tenant, admin)
	handle("POST /api/products/{id}/restock", products.Restock, authed, tenant, admin, feature(features.InventoryRestock))
	handle("POST /api/products/import", products.Import, authed, tenant, admin, feature(features.InventoryImport))

	handle("POST /api/sync/transactions", syncH.Transactions, authed, tenant, staff)
	handle("POST /api/sync/shifts", syncH.Shifts, authed, tenant, staff)
	handle("POST /api/sync/activity", syncH.Activity, authed, tenant, staff)
	suppliers, pos, supRets := &handlers.Suppliers{DB: db}, &handlers.PurchaseOrders{DB: db}, &handlers.SupplierReturns{DB: db}
	purchasing := feature(features.Purchasing)
	handle("GET /api/suppliers", suppliers.List, authed, tenant, admin, purchasing)
	handle("POST /api/suppliers", suppliers.Create, authed, tenant, admin, purchasing)
	handle("PUT /api/suppliers/{id}", suppliers.Update, authed, tenant, admin, purchasing)
	handle("DELETE /api/suppliers/{id}", suppliers.Delete, authed, tenant, admin, purchasing)
	handle("GET /api/purchase-orders", pos.List, authed, tenant, admin, purchasing)
	handle("POST /api/purchase-orders", pos.Create, authed, tenant, admin, purchasing)
	handle("GET /api/purchase-orders/{id}", pos.Get, authed, tenant, admin, purchasing)
	handle("PUT /api/purchase-orders/{id}", pos.Update, authed, tenant, admin, purchasing)
	handle("POST /api/purchase-orders/{id}/order", pos.Order, authed, tenant, admin, purchasing)
	handle("POST /api/purchase-orders/{id}/receive", pos.Receive, authed, tenant, admin, purchasing)
	handle("POST /api/purchase-orders/{id}/close", pos.Close, authed, tenant, admin, purchasing)
	handle("POST /api/purchase-orders/{id}/cancel", pos.Cancel, authed, tenant, admin, purchasing)
	writeoffs, wo := &handlers.Writeoffs{DB: db}, feature(features.InventoryWriteoff)
	handle("POST /api/sync/writeoffs", writeoffs.Report, authed, tenant, staff, wo)
	handle("GET /api/writeoffs", writeoffs.List, authed, tenant, admin, wo)
	handle("POST /api/writeoffs", writeoffs.Create, authed, tenant, admin, wo)
	handle("POST /api/writeoffs/{id}/approve", writeoffs.Approve, authed, tenant, admin, wo)
	handle("POST /api/writeoffs/{id}/reject", writeoffs.Reject, authed, tenant, admin, wo)
	handle("GET /api/supplier-returns", supRets.List, authed, tenant, admin, purchasing)
	handle("POST /api/supplier-returns", supRets.Create, authed, tenant, admin, purchasing)
	handle("GET /api/supplier-returns/{id}", supRets.Get, authed, tenant, admin, purchasing)
	handle("GET /api/reports/daily", reportH.Daily, authed, tenant, admin, feature(features.ReportsSales))
	returnsH := &handlers.Returns{DB: db}
	salesReturns := feature(features.SalesReturns)
	handle("GET /api/sales", returnsH.SalesList, authed, tenant, admin, salesReturns)
	handle("GET /api/sales/{id}", returnsH.SaleGet, authed, tenant, admin, salesReturns)
	handle("POST /api/sales/{id}/returns", returnsH.Create, authed, tenant, admin, salesReturns)
	handle("GET /api/returns", returnsH.List, authed, tenant, admin, salesReturns)
	handle("GET /api/returns/{id}", returnsH.Get, authed, tenant, admin, salesReturns)
	handle("GET /api/shifts/open", returnsH.OpenShifts, authed, tenant, admin, salesReturns)
	opnames := &handlers.StockOpnames{DB: db}
	opname := feature(features.InventoryOpname)
	handle("GET /api/stock-opnames", opnames.List, authed, tenant, admin, opname)
	handle("POST /api/stock-opnames", opnames.Create, authed, tenant, admin, opname)
	handle("GET /api/stock-opnames/{id}", opnames.Get, authed, tenant, admin, opname)
	handle("PUT /api/stock-opnames/{id}/items", opnames.SaveItems, authed, tenant, admin, opname)
	handle("DELETE /api/stock-opnames/{id}/items/{product_id}", opnames.DeleteItem, authed, tenant, admin, opname)
	handle("POST /api/stock-opnames/{id}/complete", opnames.Complete, authed, tenant, admin, opname)
	handle("POST /api/stock-opnames/{id}/cancel", opnames.Cancel, authed, tenant, admin, opname)
	handle("GET /api/reports/stock", reportH.Stock, authed, tenant, admin, feature(features.ReportsStock))

	handle("GET /api/users", users.List, authed, tenant, owner)
	handle("POST /api/users", users.Create, authed, tenant, owner)
	handle("PUT /api/users/{id}", users.Update, authed, tenant, owner)

	handle("GET /api/stores", storesH.List, authed, tenant, owner)
	handle("POST /api/stores", storesH.Create, authed, tenant, owner)
	handle("PUT /api/stores/{id}", storesH.Update, authed, tenant, owner)

	handle("POST /api/platform/auth/login", platform.Login)
	handle("GET /api/platform/features", platform.Features, platformAuth)
	handle("GET /api/platform/tenants", platform.ListTenants, platformAuth)
	handle("POST /api/platform/tenants", platform.CreateTenant, platformAuth)
	handle("GET /api/platform/tenants/{id}", platform.GetTenant, platformAuth)
	handle("PUT /api/platform/tenants/{id}", platform.UpdateTenant, platformAuth)
	handle("PUT /api/platform/tenants/{id}/features", platform.SetTenantFeatures, platformAuth)
	handle("POST /api/platform/tenants/{id}/users/{user_id}/reset-password", platform.ResetUserPassword, platformAuth)

	// Rute API yang tidak ada (atau metode salah) = JSON 404; jalur lain dilayani frontend tertanam.
	handle("/api/", func(w http.ResponseWriter, r *http.Request) {
		httpx.Error(w, http.StatusNotFound, "Alamat API tidak ditemukan.")
	})
	mux.Handle("/", web.Handler(web.Embedded()))

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           middleware.Chain(mux, middleware.Recover, middleware.Logging, middleware.SecureHeaders, middleware.CORS(cfg.CORSOrigins)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Infof("kasirgesit berjalan di %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	pruneCtx, stopPruner := context.WithCancel(context.Background())
	defer stopPruner()
	audit.StartPruner(pruneCtx, db, cfg.ActivityRetentionDays)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
