package models

import (
	"time"

	"gorm.io/gorm"
)

// Status dan alasan laporan barang rusak/kedaluwarsa (tahap 22).
const (
	WriteoffPending  = "pending"
	WriteoffApproved = "approved"
	WriteoffRejected = "rejected"
)

// StockWriteoff: laporan barang rusak/kedaluwarsa. Stok baru berkurang saat disetujui admin.
// ID dibuat klien (kunci idempoten). Uang = rupiah bulat.
type StockWriteoff struct {
	ID           string `gorm:"primaryKey;type:uuid"`
	StoreID      uint   `gorm:"not null;index;uniqueIndex:idx_writeoff_store_number"`
	Number       string `gorm:"not null;uniqueIndex:idx_writeoff_store_number"`
	ProductID    string `gorm:"type:uuid;not null;index"`
	Barcode      string `gorm:"not null;default:''"`
	Name         string `gorm:"not null"`
	Unit         string `gorm:"not null;default:''"`
	Qty          int    `gorm:"not null"`
	ApprovedQty  *int
	Reason       string `gorm:"not null"`
	Note         string `gorm:"not null;default:''"`
	Status       string `gorm:"not null;index"`
	ReportedBy   string `gorm:"type:uuid"`
	ReportedAt   time.Time
	DecidedBy    *string    `gorm:"type:uuid"`
	DecidedAt    *time.Time `gorm:"index"`
	DecisionNote string     `gorm:"not null;default:''"`
	UnitCost     int64      `gorm:"not null;default:0"`
	Loss         int64      `gorm:"not null;default:0"`
	CreatedAt    time.Time  `gorm:"index"`
}

func (w *StockWriteoff) BeforeCreate(*gorm.DB) error { ensureID(&w.ID); return nil }
