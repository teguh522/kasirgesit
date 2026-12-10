package database

import (
	"errors"
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"kasirgesit/internal/config"
	"kasirgesit/internal/models"
)

const DefaultStoreID uint = 1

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
		&models.Store{}, &models.User{}, &models.Product{},
		&models.Sale{}, &models.SaleItem{}, &models.Payment{}, &models.StockMovement{}, &models.Shift{},
	}
}

// Migrate membuat/menambah tabel (AutoMigrate: tidak pernah menghapus kolom).
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(Models()...)
}

// seed membuat toko default dan akun admin pertama bila belum ada.
func seed(db *gorm.DB, cfg *config.Config) error {
	var stores int64
	if err := db.Model(&models.Store{}).Where("id = ?", DefaultStoreID).Count(&stores).Error; err != nil {
		return err
	}
	if stores == 0 {
		if err := db.Create(&models.Store{ID: DefaultStoreID, Name: cfg.StoreName}).Error; err != nil {
			return err
		}
	}

	var count int64
	if err := db.Model(&models.User{}).Where("store_id = ? AND role = ?", DefaultStoreID, models.RoleAdmin).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	if len(cfg.AdminPassword) < 8 {
		return errors.New("belum ada admin: isi ADMIN_PASSWORD (minimal 8 karakter) untuk membuat admin pertama")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	admin := models.User{
		StoreID: DefaultStoreID, Username: cfg.AdminUsername, Name: "Admin",
		Role: models.RoleAdmin, PasswordHash: string(hash), Active: true,
	}
	if err := db.Create(&admin).Error; err != nil {
		return err
	}
	log.Printf("admin pertama dibuat: %s", admin.Username)
	return nil
}
