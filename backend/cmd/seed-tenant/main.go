// Perintah seed-tenant membuat satu tenant (usaha), toko pertama, dan owner untuk PENGEMBANGAN.
// Jalankan dari folder backend/: go run ./cmd/seed-tenant -password 'rahasia123'
// Lihat backend/doc/dev-workflow.md. Di produksi buat tenant lewat konsol platform.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"

	"github.com/jackc/pgx/v5/pgconn"

	"kasirgesit/internal/config"
	"kasirgesit/internal/database"
	"kasirgesit/internal/features"
	"kasirgesit/internal/models"
	"kasirgesit/internal/tenancy"
)

func main() {
	code := flag.String("code", "hasnamart", "kode usaha (huruf kecil, angka, tanda hubung; 3-30 karakter)")
	name := flag.String("name", "Hasna Mart", "nama usaha (juga nama toko pertama)")
	owner := flag.String("owner", "admin", "username owner")
	ownerName := flag.String("owner-name", "Admin", "nama lengkap owner")
	password := flag.String("password", "", "sandi owner, minimal 8 karakter (atau environment SEED_PASSWORD)")
	maxStores := flag.Int("max-stores", 0, "batas jumlah toko (0 = tanpa batas)")
	maxUsers := flag.Int("max-users", 0, "batas jumlah pengguna (0 = tanpa batas)")
	force := flag.Bool("force", false, "izinkan database yang bukan localhost (hati-hati)")
	flag.Parse()
	if *password == "" {
		*password = os.Getenv("SEED_PASSWORD")
	}

	if _, err := config.LoadDotEnv(".env"); err != nil {
		log.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if err := checkLocal(cfg.DatabaseDSN, *force); err != nil {
		log.Fatal(err)
	}
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	var existing models.Tenant
	if err := db.Where("code = ?", *code).Limit(1).Find(&existing).Error; err != nil {
		log.Fatal(err)
	}
	if existing.ID != 0 {
		fmt.Printf("Tenant %q sudah ada (id %d). Tidak ada yang diubah.\n", existing.Code, existing.ID)
		return
	}

	tn, st, ow, err := tenancy.CreateTenant(db, tenancy.NewTenant{
		Code: *code, Name: *name, BusinessType: features.BusinessRetail,
		OwnerUsername: *owner, OwnerName: *ownerName, OwnerPassword: *password,
		MaxStores: *maxStores, MaxUsers: *maxUsers,
	})
	var ve tenancy.ValidationError
	switch {
	case errors.As(err, &ve):
		log.Fatalf("%s", ve)
	case err != nil:
		log.Fatalf("gagal membuat tenant: %v", err)
	}
	fmt.Printf("Tenant dibuat.\n  kode usaha : %s\n  usaha      : %s (id %d)\n  toko       : %s (id %d)\n  owner      : %s\nMasuk di aplikasi dengan kode usaha, username, dan sandi tersebut.\n",
		tn.Code, tn.Name, tn.ID, st.Name, st.ID, ow.Username)
}

// checkLocal menolak database yang bukan di mesin ini, agar alat dev tidak sengaja menyentuh produksi.
func checkLocal(dsn string, force bool) error {
	pc, err := pgconn.ParseConfig(dsn)
	if err != nil {
		return fmt.Errorf("DB_DSN tidak bisa dibaca: %w", err)
	}
	if force || slices.Contains([]string{"localhost", "127.0.0.1", "::1"}, pc.Host) {
		return nil
	}
	return fmt.Errorf("host database %q bukan localhost. Perintah ini hanya untuk pengembangan; pakai -force bila Anda yakin", pc.Host)
}
