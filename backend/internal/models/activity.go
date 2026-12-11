package models

import "time"

// ActivityLog: catatan tindakan sensitif, hanya ditambah (tidak pernah diubah/dihapus aplikasi).
// Lihat doc/data-model.md, bagian Log aktivitas.
type ActivityLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	TenantID   uint      `gorm:"not null;index:idx_activity_tenant_time,priority:1" json:"-"`
	StoreID    uint      `gorm:"not null;default:0;index" json:"store_id"`
	UserID     string    `gorm:"not null;type:uuid;index" json:"user_id"`
	Role       string    `gorm:"not null" json:"role"`
	Action     string    `gorm:"not null;index" json:"action"`
	EntityType string    `gorm:"not null;default:''" json:"entity_type"`
	EntityID   string    `gorm:"not null;default:''" json:"entity_id"`
	// ClientID: id peristiwa dari perangkat (tahap 17), unik agar kirim ulang tidak tercatat dua kali.
	ClientID *string `gorm:"type:uuid;uniqueIndex" json:"-"`
	Summary    string    `gorm:"not null" json:"summary"`
	CreatedAt  time.Time `gorm:"index:idx_activity_tenant_time,priority:2,sort:desc" json:"created_at"`
}
