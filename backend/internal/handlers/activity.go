package handlers

import (
	"net/http"
	"slices"
	"strconv"
	"time"

	"gorm.io/gorm"

	"kasirgesit/internal/audit"
	"kasirgesit/internal/httpx"
	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
)

// Activity melayani pembacaan log aktivitas (hanya owner). Log ditulis oleh paket audit.
type Activity struct{ DB *gorm.DB }

type activityRow struct {
	ID         uint      `json:"id"`
	CreatedAt  time.Time `json:"created_at"`
	UserID     string    `json:"user_id"`
	UserName   string    `json:"user_name"`
	Role       string    `json:"role"`
	StoreID    uint      `json:"store_id"`
	Action     string    `json:"action"`
	EntityType string    `json:"entity_type"`
	EntityID   string    `json:"entity_id"`
	Summary    string    `json:"summary"`
}

const (
	activityDefaultPer = 50
	activityMaxPer     = 100
)

// List: GET /api/activity-logs?action=&user_id=&store_id=&from=&to=&page=&per_page= (lihat api.md).
func (h *Activity) List(w http.ResponseWriter, r *http.Request) {
	c, _ := middleware.FromContext(r.Context())
	q := r.URL.Query()
	bad := func(msg string) { httpx.Error(w, http.StatusUnprocessableEntity, msg) }

	tx := h.DB.Model(&models.ActivityLog{}).Where("activity_logs.tenant_id = ?", c.TenantID)
	if a := q.Get("action"); a != "" {
		if !slices.Contains(audit.Actions, a) {
			bad("Jenis tindakan tidak dikenal.")
			return
		}
		tx = tx.Where("activity_logs.action = ?", a)
	}
	if u := q.Get("user_id"); u != "" {
		if !validUUID(u) {
			bad("Pengguna tidak valid.")
			return
		}
		tx = tx.Where("activity_logs.user_id = ?", u)
	}
	if s := q.Get("store_id"); s != "" {
		n, err := strconv.ParseUint(s, 10, 32)
		if err != nil {
			bad("Toko tidak valid.")
			return
		}
		tx = tx.Where("activity_logs.store_id = ?", uint(n))
	}
	loc, err := time.LoadLocation(reportTZ)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
		return
	}
	day := func(key string) (time.Time, bool) {
		v := q.Get(key)
		if v == "" {
			return time.Time{}, true
		}
		t, err := time.ParseInLocation("2006-01-02", v, loc)
		return t, err == nil
	}
	from, okF := day("from")
	to, okT := day("to")
	if !okF || !okT {
		bad("Tanggal tidak valid. Gunakan format TTTT-BB-HH.")
		return
	}
	if !from.IsZero() {
		tx = tx.Where("activity_logs.created_at >= ?", from)
	}
	if !to.IsZero() {
		tx = tx.Where("activity_logs.created_at < ?", to.AddDate(0, 0, 1))
	}

	page, per := 1, activityDefaultPer
	if v := q.Get("page"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			bad("Halaman tidak valid.")
			return
		}
		page = n
	}
	if v := q.Get("per_page"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > activityMaxPer {
			bad("Jumlah per halaman harus 1 sampai 100.")
			return
		}
		per = n
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal memuat log aktivitas. Coba lagi.")
		return
	}
	items := []activityRow{}
	if err := tx.Select("activity_logs.id, activity_logs.created_at, activity_logs.user_id, COALESCE(users.name, '') AS user_name, "+
		"activity_logs.role, activity_logs.store_id, activity_logs.action, activity_logs.entity_type, activity_logs.entity_id, activity_logs.summary").
		Joins("LEFT JOIN users ON users.id = activity_logs.user_id").
		Order("activity_logs.created_at DESC, activity_logs.id DESC").
		Limit(per).Offset((page - 1) * per).Scan(&items).Error; err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal memuat log aktivitas. Coba lagi.")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "page": page, "per_page": per})
}
