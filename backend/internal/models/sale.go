package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	PayCash     = "cash"
	PayQRIS     = "qris"
	PayTransfer = "transfer"

	SaleCompleted = "completed"

	ReasonSale           = "sale"
	ReasonRestock        = "restock"
	ReasonAdjustment     = "adjustment"
	ReasonReturn         = "return"
	ReasonSupplierReturn = "supplier_return"
	ReasonWriteoff       = "writeoff"
)

// Sale: transaksi penjualan yang dibuat di perangkat (offline) lalu dikirim ke server.
// Uang dalam rupiah bulat. Data penjualan tidak pernah dihapus.
// Lihat backend/doc/data-model.md.
type Sale struct {
	ID        string  `gorm:"primaryKey;type:uuid" json:"id"` // dibuat di client (kunci idempotensi)
	StoreID   uint    `gorm:"not null;index;uniqueIndex:idx_sale_store_receipt" json:"store_id"`
	ReceiptNo string  `gorm:"not null;uniqueIndex:idx_sale_store_receipt" json:"receipt_no"`
	DeviceID  string  `gorm:"not null" json:"device_id"`
	CashierID string  `gorm:"type:uuid;not null;index" json:"cashier_id"`
	SyncedBy  string  `gorm:"type:uuid;not null" json:"synced_by"`
	ShiftID   *string `gorm:"type:uuid" json:"shift_id"`

	Subtotal int64 `gorm:"not null" json:"subtotal"`
	Discount int64 `gorm:"not null" json:"discount"`
	Total    int64 `gorm:"not null" json:"total"`
	Paid     int64 `gorm:"not null" json:"paid"`
	Change   int64 `gorm:"not null" json:"change"`

	Status    string    `gorm:"not null;default:completed" json:"status"`
	SoldAt    time.Time `gorm:"not null;index" json:"sold_at"` // jam perangkat
	CreatedAt time.Time `json:"created_at"`                    // waktu diterima server

	Items    []SaleItem `gorm:"foreignKey:SaleID;constraint:OnDelete:CASCADE" json:"items,omitempty"`
	Payments []Payment  `gorm:"foreignKey:SaleID;constraint:OnDelete:CASCADE" json:"payments,omitempty"`
}

// SaleItem menyalin nama/harga saat transaksi agar riwayat tidak berubah bila produk diedit.
type SaleItem struct {
	ID        string `gorm:"primaryKey;type:uuid" json:"id"`
	SaleID    string `gorm:"type:uuid;not null;index" json:"sale_id"`
	StoreID   uint   `gorm:"not null;index" json:"store_id"`
	ProductID string `gorm:"type:uuid;not null;index" json:"product_id"` // tanpa FK: produk hanya di-soft-delete
	Barcode   string `gorm:"not null" json:"barcode"`
	Name      string `gorm:"not null" json:"name"`
	Qty       int    `gorm:"not null" json:"qty"`
	UnitPrice int64  `gorm:"not null" json:"unit_price"`
	CostPrice int64  `gorm:"not null" json:"cost_price"`
	Discount  int64  `gorm:"not null" json:"discount"`
	LineTotal int64  `gorm:"not null" json:"line_total"`
}

// Payment.Amount = bagian dari total yang dialokasikan ke metode ini (bukan uang diterima).
type Payment struct {
	ID      string `gorm:"primaryKey;type:uuid" json:"id"`
	SaleID  string `gorm:"type:uuid;not null;index" json:"sale_id"`
	StoreID uint   `gorm:"not null;index" json:"store_id"`
	Method  string `gorm:"not null" json:"method"`
	Amount  int64  `gorm:"not null" json:"amount"`
}

// StockMovement: kartu stok. QtyChange negatif = barang keluar.
type StockMovement struct {
	ID        string    `gorm:"primaryKey;type:uuid" json:"id"`
	StoreID   uint      `gorm:"not null;index" json:"store_id"`
	ProductID string    `gorm:"type:uuid;not null;index" json:"product_id"`
	QtyChange int       `gorm:"not null" json:"qty_change"`
	Reason    string    `gorm:"not null" json:"reason"`
	RefID     *string   `gorm:"type:uuid;index" json:"ref_id"`
	Note      string    `gorm:"not null;default:''" json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

func ensureID(id *string) {
	if *id == "" {
		*id = uuid.NewString()
	}
}

func (s *SaleItem) BeforeCreate(*gorm.DB) error      { ensureID(&s.ID); return nil }
func (p *Payment) BeforeCreate(*gorm.DB) error       { ensureID(&p.ID); return nil }
func (m *StockMovement) BeforeCreate(*gorm.DB) error { ensureID(&m.ID); return nil }
