package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Penyelesaian retur ke supplier (tahap 21).
const (
	ResolutionRefund      = "refund"
	ResolutionCredit      = "credit"
	ResolutionReplacement = "replacement"
)

// SupplierReturn: retur barang dari toko ke supplier. Langsung selesai saat dibuat, tidak bisa diubah.
// ID dibuat klien (kunci idempotensi). Total dalam rupiah bulat.
type SupplierReturn struct {
	ID         string    `gorm:"primaryKey;type:uuid"`
	StoreID    uint      `gorm:"not null;index;uniqueIndex:idx_supret_store_number"`
	Number     string    `gorm:"not null;uniqueIndex:idx_supret_store_number"`
	SupplierID string    `gorm:"type:uuid;not null;index"`
	Resolution string    `gorm:"not null"`
	Reference  string    `gorm:"not null;default:''"`
	Note       string    `gorm:"not null;default:''"`
	Total      int64     `gorm:"not null"`
	CreatedBy  string    `gorm:"type:uuid"`
	CreatedAt  time.Time `gorm:"index"`
}

type SupplierReturnItem struct {
	ID        string `gorm:"primaryKey;type:uuid"`
	ReturnID  string `gorm:"type:uuid;not null;index"`
	ProductID string `gorm:"type:uuid;not null"`
	Barcode   string `gorm:"not null;default:''"`
	Name      string `gorm:"not null"`
	Unit      string `gorm:"not null;default:''"`
	Qty       int    `gorm:"not null"`
	UnitCost  int64  `gorm:"not null"`
	LineTotal int64  `gorm:"not null"`
	Reason    string `gorm:"not null"`
}

func (r *SupplierReturn) BeforeCreate(*gorm.DB) error { ensureID(&r.ID); return nil }
func (i *SupplierReturnItem) BeforeCreate(*gorm.DB) error {
	if i.ID == "" {
		i.ID = uuid.NewString()
	}
	return nil
}
