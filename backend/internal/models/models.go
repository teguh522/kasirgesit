package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	RoleOwner   = "owner" // seluruh tenant (tahap 7)
	RoleAdmin   = "admin"
	RoleCashier = "cashier"
)

// Store = toko/cabang milik satu tenant (tahap 7).
type Store struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TenantID  uint      `gorm:"not null;default:0;index" json:"tenant_id"`
	Active    bool      `gorm:"not null;default:true" json:"active"`
	Name      string    `gorm:"not null" json:"name"`
	Address   string    `json:"address"`
	Footer    string    `json:"footer"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type User struct {
	ID           string `gorm:"primaryKey;type:uuid" json:"id"`
	TenantID     uint   `gorm:"not null;default:0;index;uniqueIndex:idx_user_tenant_username" json:"tenant_id"`
	Username     string `gorm:"not null;uniqueIndex:idx_user_tenant_username" json:"username"`
	Name         string `gorm:"not null" json:"name"`
	Role         string `gorm:"not null" json:"role"`
	PasswordHash string `gorm:"not null" json:"-"`
	Active       bool   `gorm:"not null;default:true" json:"active"`
	// TokenVersion naik untuk mencabut semua token pengguna ini (tahap 16); token memuatnya sebagai `tv`.
	TokenVersion int       `gorm:"not null;default:0" json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (u *User) BeforeCreate(*gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.NewString()
	}
	return nil
}

// Product: uang disimpan sebagai rupiah bulat (int64), tanpa desimal.
// UpdatedAt dan DeletedAt dipakai untuk sinkronisasi (pull perubahan sejak waktu tertentu).
type Product struct {
	ID        string         `gorm:"primaryKey;type:uuid" json:"id"`
	StoreID   uint           `gorm:"not null;index;uniqueIndex:idx_product_store_barcode,where:deleted_at IS NULL" json:"store_id"`
	Barcode   string         `gorm:"not null;uniqueIndex:idx_product_store_barcode,where:deleted_at IS NULL" json:"barcode"`
	Name      string         `gorm:"not null;index" json:"name"`
	Category  string         `gorm:"index" json:"category"`
	Unit      string         `gorm:"not null;default:pcs" json:"unit"`
	CostPrice int64          `gorm:"not null;default:0" json:"cost_price"`
	SellPrice int64          `gorm:"not null;default:0" json:"sell_price"`
	Stock     int            `gorm:"not null;default:0" json:"stock"`
	MinStock  int            `gorm:"not null;default:0" json:"min_stock"`
	Active    bool           `gorm:"not null;default:true" json:"active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `gorm:"index" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitzero"`
}

func (p *Product) BeforeCreate(*gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	return nil
}
