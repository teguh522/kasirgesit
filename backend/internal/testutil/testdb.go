// Package testutil membantu tes yang butuh Postgres (TEST_DB_DSN).
package testutil

import (
	"os"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"kasirgesit/internal/database"
)

// Open membuka database tes dan MENGHAPUS semua tabel aplikasi. Nama database wajib memuat "test".
// Tes dilewati bila TEST_DB_DSN kosong. Bila migrate true, skema dibuat ulang lewat database.Migrate.
func Open(t *testing.T, migrate bool) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Skip("TEST_DB_DSN tidak diisi: tes database dilewati")
	}
	if !strings.Contains(strings.ToLower(dsn), "test") {
		t.Fatal("TEST_DB_DSN harus mengarah ke database yang namanya memuat 'test' (tes menghapus tabel)")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { // tutup koneksi agar ratusan tes tidak melampaui max_connections Postgres
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	ms := database.Models()
	for i := len(ms) - 1; i >= 0; i-- {
		if err := db.Migrator().DropTable(ms[i]); err != nil {
			t.Fatal(err)
		}
	}
	if migrate {
		if err := database.Migrate(db); err != nil {
			t.Fatal(err)
		}
	}
	return db
}
