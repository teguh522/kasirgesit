package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"kasirgesit/internal/config"
	"kasirgesit/internal/database"
	"kasirgesit/internal/handlers"
	"kasirgesit/internal/httpx"
	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
	"kasirgesit/internal/web"
)

func main() {
	// Muat backend/.env bila ada (environment yang sudah ada tidak ditimpa).
	loaded, err := config.LoadDotEnv(".env")
	if err != nil {
		log.Fatal(err)
	}
	if loaded {
		log.Print("konfigurasi dimuat dari .env")
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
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

	authed := middleware.Auth([]byte(cfg.JWTSecret))
	admin := middleware.RequireRole(models.RoleAdmin)
	staff := middleware.RequireRole(models.RoleAdmin, models.RoleCashier)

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
	handle("GET /api/me", auth.Me, authed)

	handle("GET /api/store", store.Get, authed, staff)
	handle("PUT /api/store", store.Update, authed, admin)

	handle("GET /api/products", products.List, authed, staff)
	handle("GET /api/products/{id}", products.Get, authed, staff)
	handle("POST /api/products", products.Create, authed, admin)
	handle("PUT /api/products/{id}", products.Update, authed, admin)
	handle("DELETE /api/products/{id}", products.Delete, authed, admin)
	handle("POST /api/products/{id}/restock", products.Restock, authed, admin)
	handle("POST /api/products/import", products.Import, authed, admin)

	handle("POST /api/sync/transactions", syncH.Transactions, authed, staff)
	handle("POST /api/sync/shifts", syncH.Shifts, authed, staff)
	handle("GET /api/reports/daily", reportH.Daily, authed, admin)
	handle("GET /api/reports/stock", reportH.Stock, authed, admin)

	handle("GET /api/users", users.List, authed, admin)
	handle("POST /api/users", users.Create, authed, admin)
	handle("PUT /api/users/{id}", users.Update, authed, admin)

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
		log.Printf("kasirgesit berjalan di %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
