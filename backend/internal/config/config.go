package config

import (
	"fmt"
	"os"
	"strconv"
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
	// ActivityRetentionDays: masa simpan log aktivitas (tahap 18). 0 = tanpa batas.
	ActivityRetentionDays int
	// RateUserBurst/RateUserPerSec: token bucket per pengguna (tahap 19). 0 pada salah satunya = nonaktif.
	// LogFile: berkas log peringatan/galat logrus (tahap 20); "off" = hanya konsol.
	LogFile        string
	RateUserBurst  int
	RateUserPerSec float64
}

func Load() (*Config, error) {
	c := &Config{
		Port:                  env("PORT", "8080"),
		DatabaseDSN:           env("DB_DSN", "host=localhost user=kasirgesit password=kasirgesit dbname=kasirgesit port=5433 sslmode=disable TimeZone=Asia/Jakarta"),
		JWTSecret:             os.Getenv("JWT_SECRET"),
		PlatformAdminUsername: strings.ToLower(strings.TrimSpace(env("PLATFORM_ADMIN_USERNAME", "platform"))),
		PlatformAdminPassword: os.Getenv("PLATFORM_ADMIN_PASSWORD"),
		TrustProxy:            env("TRUSTED_PROXY", "false") == "true",
		LogFile:               env("LOG_FILE", "logs/app.log"),
	}
	for o := range strings.SplitSeq(env("CORS_ORIGINS", "http://localhost:5173"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.CORSOrigins = append(c.CORSOrigins, o)
		}
	}
	days, err := strconv.Atoi(env("ACTIVITY_RETENTION_DAYS", "183"))
	if err != nil || days < 0 {
		return nil, fmt.Errorf("ACTIVITY_RETENTION_DAYS harus bilangan bulat 0 atau lebih (0 = tanpa batas), bukan %q", os.Getenv("ACTIVITY_RETENTION_DAYS"))
	}
	c.ActivityRetentionDays = days
	burst, err := strconv.Atoi(env("RATE_USER_BURST", "120"))
	if err != nil || burst < 0 {
		return nil, fmt.Errorf("RATE_USER_BURST harus bilangan bulat 0 atau lebih (0 = nonaktif), bukan %q", os.Getenv("RATE_USER_BURST"))
	}
	perSec, err := strconv.ParseFloat(env("RATE_USER_PER_SEC", "20"), 64)
	if err != nil || perSec < 0 {
		return nil, fmt.Errorf("RATE_USER_PER_SEC harus angka 0 atau lebih (0 = nonaktif), bukan %q", os.Getenv("RATE_USER_PER_SEC"))
	}
	c.RateUserBurst, c.RateUserPerSec = burst, perSec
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
