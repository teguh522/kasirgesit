package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Port        string
	DatabaseDSN string
	JWTSecret   string
	// Platform admin pertama (tahap 7). Kosong = tidak dibuat.
	PlatformAdminUsername string
	PlatformAdminPassword string
	CORSOrigins           []string
	// TrustProxy: percaya X-Forwarded-For (hanya bila server di belakang proxy tepercaya).
	TrustProxy bool
}

func Load() (*Config, error) {
	c := &Config{
		Port:                  env("PORT", "8080"),
		DatabaseDSN:           env("DB_DSN", "host=localhost user=kasirgesit password=kasirgesit dbname=kasirgesit port=5433 sslmode=disable TimeZone=Asia/Jakarta"),
		JWTSecret:             os.Getenv("JWT_SECRET"),
		PlatformAdminUsername: strings.ToLower(strings.TrimSpace(env("PLATFORM_ADMIN_USERNAME", "platform"))),
		PlatformAdminPassword: os.Getenv("PLATFORM_ADMIN_PASSWORD"),
		TrustProxy:            env("TRUSTED_PROXY", "false") == "true",
	}
	for o := range strings.SplitSeq(env("CORS_ORIGINS", "http://localhost:5173"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.CORSOrigins = append(c.CORSOrigins, o)
		}
	}
	if len(c.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET wajib diisi minimal 32 karakter")
	}
	if c.PlatformAdminPassword != "" && len(c.PlatformAdminPassword) < 12 {
		return nil, fmt.Errorf("PLATFORM_ADMIN_PASSWORD minimal 12 karakter")
	}
	return c, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
