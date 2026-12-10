package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Port          string
	DatabaseDSN   string
	JWTSecret     string
	AdminUsername string
	AdminPassword string
	StoreName     string
	CORSOrigins   []string
	// TrustProxy: percaya X-Forwarded-For (hanya bila server di belakang proxy tepercaya).
	TrustProxy bool
}

func Load() (*Config, error) {
	c := &Config{
		Port:          env("PORT", "8080"),
		DatabaseDSN:   env("DB_DSN", "host=localhost user=kasirgesit password=kasirgesit dbname=kasirgesit port=5433 sslmode=disable TimeZone=Asia/Jakarta"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		AdminUsername: env("ADMIN_USERNAME", "admin"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
		StoreName:     env("STORE_NAME", "Hasna Mart"),
		TrustProxy:    env("TRUSTED_PROXY", "false") == "true",
	}
	for o := range strings.SplitSeq(env("CORS_ORIGINS", "http://localhost:5173"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.CORSOrigins = append(c.CORSOrigins, o)
		}
	}
	if len(c.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET wajib diisi minimal 32 karakter")
	}
	return c, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
