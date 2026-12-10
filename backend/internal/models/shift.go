package models

import "time"

// Shift: sesi kasir di satu perangkat, dibuat offline lalu dikirim (dua kali: buka, tutup).
// Lihat backend/doc/data-model.md.
type Shift struct {
	ID           string     `gorm:"primaryKey;type:uuid" json:"id"` // dibuat di client
	StoreID      uint       `gorm:"not null;index" json:"store_id"`
	DeviceID     string     `gorm:"not null" json:"device_id"`
	CashierID    string     `gorm:"type:uuid;not null;index" json:"cashier_id"` // pembuka shift
	OpenedAt     time.Time  `gorm:"not null;index" json:"opened_at"`
	ClosedAt     *time.Time `json:"closed_at"`
	OpeningCash  int64      `gorm:"not null" json:"opening_cash"`
	ExpectedCash *int64     `json:"expected_cash"`
	CountedCash  *int64     `json:"counted_cash"`
	Note         string     `gorm:"not null;default:''" json:"note"`
	SyncedBy     string     `gorm:"type:uuid;not null" json:"synced_by"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
