package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Status stok opname. Alur: draft -> completed, atau draft -> cancelled.
const (
	OpnameDraft     = "draft"
	OpnameCompleted = "completed"
	OpnameCancelled = "cancelled"
)

// StockOpname: sesi pencocokan stok fisik dengan stok sistem (tahap 10). Per toko.
type StockOpname struct {
	ID          string  `gorm:"primaryKey;type:uuid"`
	StoreID     uint    `gorm:"not null;index;uniqueIndex:idx_opname_store_number"`
	Number      string  `gorm:"not null;uniqueIndex:idx_opname_store_number"`
	Status      string  `gorm:"not null;index"`
	Note        string  `gorm:"not null;default:''"`
	CreatedBy   string  `gorm:"type:uuid"`
	CompletedBy *string `gorm:"type:uuid"`
	CompletedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (o *StockOpname) BeforeCreate(*gorm.DB) error { ensureID(&o.ID); return nil }

// StockOpnameItem: hasil hitung satu produk. SystemQty adalah stok sistem saat produk dihitung (snapshot).
type StockOpnameItem struct {
	ID         string    `gorm:"primaryKey;type:uuid"`
	OpnameID   string    `gorm:"type:uuid;not null;uniqueIndex:idx_opname_item_product"`
	ProductID  string    `gorm:"type:uuid;not null;uniqueIndex:idx_opname_item_product"`
	Barcode    string    `gorm:"not null;default:''"`
	Name       string    `gorm:"not null"`
	Unit       string    `gorm:"not null;default:''"`
	CostPrice  int64     `gorm:"not null;default:0"`
	SystemQty  int       `gorm:"not null"`
	CountedQty int       `gorm:"not null"`
	CountedAt  time.Time `gorm:"not null"`
}

func (i *StockOpnameItem) BeforeCreate(*gorm.DB) error {
	if i.ID == "" {
		i.ID = uuid.NewString()
	}
	return nil
}
