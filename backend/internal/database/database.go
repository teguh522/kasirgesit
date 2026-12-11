package database

import (
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"kasirgesit/internal/config"
	"kasirgesit/internal/models"
)

func Connect(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DatabaseDSN), &gorm.Config{TranslateError: true})
	if err != nil {
		return nil, err
	}
	if err := Migrate(db); err != nil {
		return nil, err
	}
	if err := seed(db, cfg); err != nil {
		return nil, err
	}
	return db, nil
}

// Models adalah daftar model berurutan (induk sebelum anak agar FK terbentuk).
// Dipakai Migrate dan tes agar daftarnya tidak pernah berbeda.
func Models() []any {
	return []any{
		&models.Tenant{}, &models.PlatformUser{},
		&models.Store{}, &models.User{}, &models.UserStore{}, &models.TenantFeature{}, &models.Product{},
		&models.Sale{}, &models.SaleItem{}, &models.Payment{}, &models.StockMovement{}, &models.Shift{},
		&models.Supplier{}, &models.PurchaseOrder{}, &models.PurchaseOrderItem{},
		&models.StockOpname{}, &models.StockOpnameItem{},
		&models.SaleReturn{}, &models.SaleReturnItem{},
		&models.ActivityLog{},
	}
}

// Migrate membuat/menambah tabel (AutoMigrate: tidak pernah menghapus kolom).
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(Models()...)
}

// seed membuat platform admin pertama bila PLATFORM_ADMIN_PASSWORD diisi dan belum ada platform admin.
// Tenant dan toko tidak lagi dibuat dari environment (tahap 7); gunakan konsol platform.
func seed(db *gorm.DB, cfg *config.Config) error {
	var n int64
	if err := db.Model(&models.PlatformUser{}).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	if cfg.PlatformAdminPassword == "" {
		log.Print("peringatan: belum ada platform admin; isi PLATFORM_ADMIN_PASSWORD (minimal 12 karakter) untuk membuatnya")
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.PlatformAdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	pu := models.PlatformUser{Username: cfg.PlatformAdminUsername, Name: "Platform Admin", PasswordHash: string(hash), Active: true}
	if err := db.Create(&pu).Error; err != nil {
		return err
	}
	log.Printf("platform admin pertama dibuat: %s", pu.Username)
	return nil
}
