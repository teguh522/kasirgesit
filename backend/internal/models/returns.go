package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SaleReturn: retur penjualan per barang (tahap 11). Merujuk struk asal tanpa mengubahnya.
// ID dibuat klien (kunci idempotensi). Total dalam rupiah bulat.
type SaleReturn struct {
	ID        string    `gorm:"primaryKey;type:uuid"`
	StoreID   uint      `gorm:"not null;index;uniqueIndex:idx_return_store_number"`
	Number    string    `gorm:"not null;uniqueIndex:idx_return_store_number"`
	SaleID    string    `gorm:"type:uuid;not null;index"`
	ReceiptNo string    `gorm:"not null;default:''"`
	Method    string    `gorm:"not null"`
	Total     int64     `gorm:"not null"`
	Reason    string    `gorm:"not null;default:''"`
	ShiftID   *string   `gorm:"type:uuid"`
	CreatedBy string    `gorm:"type:uuid"`
	CreatedAt time.Time `gorm:"index"`
}

// SaleReturnItem: baris retur. Restock false = barang rusak (stok tidak bertambah).
type SaleReturnItem struct {
	ID         string `gorm:"primaryKey;type:uuid"`
	ReturnID   string `gorm:"type:uuid;not null;index"`
	StoreID    uint   `gorm:"not null;index"`
	SaleItemID string `gorm:"type:uuid;not null;index"`
	ProductID  string `gorm:"type:uuid;not null"`
	Barcode    string `gorm:"not null;default:''"`
	Name       string `gorm:"not null"`
	Qty        int    `gorm:"not null"`
	UnitPrice  int64  `gorm:"not null"`
	CostPrice  int64  `gorm:"not null"`
	Amount     int64  `gorm:"not null"`
	Restock    bool   `gorm:"not null"`
}

func (r *SaleReturn) BeforeCreate(*gorm.DB) error { ensureID(&r.ID); return nil }
func (i *SaleReturnItem) BeforeCreate(*gorm.DB) error {
	if i.ID == "" {
		i.ID = uuid.NewString()
	}
	return nil
}
