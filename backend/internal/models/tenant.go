package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	TenantActive    = "active"
	TenantSuspended = "suspended"
)

// Tenant = satu usaha (pelanggan SaaS). Punya banyak toko dan pengguna.
type Tenant struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Code         string    `gorm:"not null;uniqueIndex" json:"code"`
	Name         string    `gorm:"not null" json:"name"`
	BusinessType string    `gorm:"not null" json:"business_type"`
	Status       string    `gorm:"not null;default:active" json:"status"`
	MaxStores    int       `gorm:"not null;default:1" json:"max_stores"` // 0 = tanpa batas
	MaxUsers     int       `gorm:"not null;default:5" json:"max_users"`  // 0 = tanpa batas
	// Langganan (tahap 24): tanggal YYYY-MM-DD zona Asia/Jakarta; kosong = tanpa batas.
	Plan              string    `gorm:"not null;default:''" json:"plan"` // "" | monthly | yearly
	SubscriptionStart string    `gorm:"not null;default:''" json:"subscription_start"`
	SubscriptionEnd   string    `gorm:"not null;default:''" json:"subscription_end"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// UserStore = akses pengguna (admin/kasir) ke toko. Owner tidak memakai tabel ini.
type UserStore struct {
	UserID  string `gorm:"primaryKey;type:uuid" json:"user_id"`
	StoreID uint   `gorm:"primaryKey;index" json:"store_id"`
}

// TenantFeature = modul yang aktif untuk tenant. Fitur inti tidak disimpan.
type TenantFeature struct {
	TenantID   uint   `gorm:"primaryKey" json:"tenant_id"`
	FeatureKey string `gorm:"primaryKey" json:"feature_key"`
}

// PlatformUser = pengelola platform Kasirgesit (bukan pengguna tenant).
type PlatformUser struct {
	ID           string    `gorm:"primaryKey;type:uuid" json:"id"`
	Username     string    `gorm:"not null;uniqueIndex" json:"username"`
	Name         string    `gorm:"not null" json:"name"`
	PasswordHash string    `gorm:"not null" json:"-"`
	Active       bool      `gorm:"not null;default:true" json:"active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (u *PlatformUser) BeforeCreate(*gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.NewString()
	}
	return nil
}
