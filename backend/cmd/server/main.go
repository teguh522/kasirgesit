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
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	auth := handlers.NewAuth(db, []byte(cfg.JWTSecret))
	products := &handlers.Product{DB: db}
	users := &handlers.User{DB: db}
	store := &handlers.Store{DB: db}

	authed := middleware.Auth([]byte(cfg.JWTSecret))
	admin := middleware.RequireRole(models.RoleAdmin)
	staff := middleware.RequireRole(models.RoleAdmin, models.RoleCashier)

	mux := http.NewServeMux()
	handle := func(pattern string, h http.HandlerFunc, mws ...middleware.Func) {
		mux.Handle(pattern, middleware.Chain(h, mws...))
	}

	handle("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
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

	handle("GET /api/users", users.List, authed, admin)
	handle("POST /api/users", users.Create, authed, admin)
	handle("PUT /api/users/{id}", users.Update, authed, admin)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           middleware.Chain(mux, middleware.Recover, middleware.Logging, middleware.CORS(cfg.CORSOrigins)),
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
