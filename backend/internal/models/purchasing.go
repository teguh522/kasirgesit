package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Status pesanan pembelian (PO). Alur: draft -> ordered -> partial -> received; cancelled dari draft/ordered.
const (
	POStatusDraft     = "draft"
	POStatusOrdered   = "ordered"
	POStatusPartial   = "partial"
	POStatusReceived  = "received"
	POStatusCancelled = "cancelled"
)

// Supplier: pemasok barang per toko. Soft delete karena PO lama merujuknya.
// Active sengaja tanpa tag default agar nilai false tersimpan apa adanya (lihat tenancy.SetLimits untuk jebakan GORM).
type Supplier struct {
	ID        string         `gorm:"primaryKey;type:uuid" json:"id"`
	StoreID   uint           `gorm:"not null;index" json:"store_id"`
	Name      string         `gorm:"not null" json:"name"`
	Phone     string         `gorm:"not null;default:''" json:"phone"`
	Address   string         `gorm:"not null;default:''" json:"address"`
	Note      string         `gorm:"not null;default:''" json:"note"`
	Active    bool           `gorm:"not null" json:"active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (s *Supplier) BeforeCreate(*gorm.DB) error { ensureID(&s.ID); return nil }

// PurchaseOrder: pesanan pembelian ke supplier. Total dihitung server.
type PurchaseOrder struct {
	ID           string     `gorm:"primaryKey;type:uuid"`
	StoreID      uint       `gorm:"not null;index;uniqueIndex:idx_po_store_number"`
	Number       string     `gorm:"not null;uniqueIndex:idx_po_store_number"`
	SupplierID   string     `gorm:"type:uuid;not null;index"`
	Status       string     `gorm:"not null;index"`
	ExpectedDate *time.Time `gorm:"type:date"`
	Note         string     `gorm:"not null;default:''"`
	Total        int64      `gorm:"not null;default:0"`
	CreatedBy    string     `gorm:"type:uuid"`
	OrderedAt    *time.Time
	CompletedAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (p *PurchaseOrder) BeforeCreate(*gorm.DB) error { ensureID(&p.ID); return nil }

// PurchaseOrderItem: baris PO. Nama, barcode, dan satuan disalin dari produk saat PO dibuat.
type PurchaseOrderItem struct {
	ID              string `gorm:"primaryKey;type:uuid"`
	PurchaseOrderID string `gorm:"type:uuid;not null;index"`
	ProductID       string `gorm:"type:uuid;not null;index"`
	Barcode         string `gorm:"not null;default:''"`
	Name            string `gorm:"not null"`
	Unit            string `gorm:"not null;default:''"`
	QtyOrdered      int    `gorm:"not null"`
	QtyReceived     int    `gorm:"not null;default:0"`
	UnitCost        int64  `gorm:"not null"`
	LineTotal       int64  `gorm:"not null"`
}

func (i *PurchaseOrderItem) BeforeCreate(*gorm.DB) error {
	if i.ID == "" {
		i.ID = uuid.NewString()
	}
	return nil
}
