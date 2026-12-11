package handlers

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"kasirgesit/internal/audit"
	"kasirgesit/internal/httpx"
	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
)

// Activity melayani pembacaan log aktivitas (hanya owner). Log ditulis oleh paket audit.
type Activity struct {
	DB *gorm.DB
	// RetentionDays: masa simpan yang diumumkan ke klien (0 = tanpa batas); pemangkasan dilakukan audit.StartPruner.
	RetentionDays int
}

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

// filtered membangun query terfilter dari parameter bersama (daftar dan ekspor). ok=false: jawaban galat sudah ditulis.
func (h *Activity) filtered(w http.ResponseWriter, r *http.Request) (tx *gorm.DB, from, to time.Time, ok bool) {
	c, _ := middleware.FromContext(r.Context())
	q := r.URL.Query()
	bad := func(msg string) (*gorm.DB, time.Time, time.Time, bool) {
		httpx.Error(w, http.StatusUnprocessableEntity, msg)
		return nil, time.Time{}, time.Time{}, false
	}

	tx = h.DB.Model(&models.ActivityLog{}).Where("activity_logs.tenant_id = ?", c.TenantID)
	if a := q.Get("action"); a != "" {
		if !slices.Contains(audit.Actions, a) {
			return bad("Jenis tindakan tidak dikenal.")
		}
		tx = tx.Where("activity_logs.action = ?", a)
	}
	if u := q.Get("user_id"); u != "" {
		if !validUUID(u) {
			return bad("Pengguna tidak valid.")
		}
		tx = tx.Where("activity_logs.user_id = ?", u)
	}
	if s := q.Get("store_id"); s != "" {
		n, err := strconv.ParseUint(s, 10, 32)
		if err != nil {
			return bad("Toko tidak valid.")
		}
		tx = tx.Where("activity_logs.store_id = ?", uint(n))
	}
	loc, err := time.LoadLocation(reportTZ)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
		return nil, from, to, false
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
		return bad("Tanggal tidak valid. Gunakan format TTTT-BB-HH.")
	}
	if !from.IsZero() {
		tx = tx.Where("activity_logs.created_at >= ?", from)
	}
	if !to.IsZero() {
		tx = tx.Where("activity_logs.created_at < ?", to.AddDate(0, 0, 1))
	}
	return tx, from, to, true
}

const activitySelect = "activity_logs.id, activity_logs.created_at, activity_logs.user_id, COALESCE(users.name, '') AS user_name, " +
	"activity_logs.role, activity_logs.store_id, activity_logs.action, activity_logs.entity_type, activity_logs.entity_id, activity_logs.summary"

// List: GET /api/activity-logs?action=&user_id=&store_id=&from=&to=&page=&per_page= (lihat api.md).
func (h *Activity) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	tx, _, _, ok := h.filtered(w, r)
	if !ok {
		return
	}
	bad := func(msg string) { httpx.Error(w, http.StatusUnprocessableEntity, msg) }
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
	if err := tx.Select(activitySelect).
		Joins("LEFT JOIN users ON users.id = activity_logs.user_id").
		Order("activity_logs.created_at DESC, activity_logs.id DESC").
		Limit(per).Offset((page - 1) * per).Scan(&items).Error; err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal memuat log aktivitas. Coba lagi.")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "page": page, "per_page": per, "retention_days": h.RetentionDays})
}

const activityExportMax = 20000

// csvCell membersihkan satu sel: kutip ganda digandakan dan awalan rumus (= + - @ tab CR) diberi petik di depan.
func csvCell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		s = "'" + s
	}
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

// Export: GET /api/activity-logs/export (CSV, owner). Lihat api.md, tahap 18.
func (h *Activity) Export(w http.ResponseWriter, r *http.Request) {
	tx, from, to, ok := h.filtered(w, r)
	if !ok {
		return
	}
	var total int64
	if err := tx.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal membuat berkas. Coba lagi.")
		return
	}
	if total > activityExportMax {
		httpx.Error(w, http.StatusUnprocessableEntity, fmt.Sprintf("Log terlalu banyak untuk satu unduhan (%d baris). Persempit rentang tanggal.", total))
		return
	}
	items := []activityRow{}
	if err := tx.Select(activitySelect).
		Joins("LEFT JOIN users ON users.id = activity_logs.user_id").
		Order("activity_logs.created_at ASC, activity_logs.id ASC").Scan(&items).Error; err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal membuat berkas. Coba lagi.")
		return
	}
	c, _ := middleware.FromContext(r.Context())
	storeNames := map[uint]string{0: "Seluruh usaha"}
	var stores []models.Store
	h.DB.Select("id", "name").Where("tenant_id = ?", c.TenantID).Find(&stores)
	for _, s := range stores {
		storeNames[s.ID] = s.Name
	}
	loc, _ := time.LoadLocation(reportTZ)

	var b strings.Builder
	b.WriteString("\uFEFF")
	b.WriteString("Waktu,Pengguna,Peran,Toko,Tindakan,Keterangan\r\n")
	for _, it := range items {
		store, ok := storeNames[it.StoreID]
		if !ok {
			store = fmt.Sprintf("Toko %d", it.StoreID)
		}
		user := it.UserName
		if user == "" {
			user = "Pengguna dihapus"
		}
		row := []string{it.CreatedAt.In(loc).Format("2006-01-02 15:04"), user, it.Role, store, it.Action, it.Summary}
		for i, v := range row {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(csvCell(v))
		}
		b.WriteString("\r\n")
	}

	name := "log-aktivitas"
	if !from.IsZero() {
		name += "-" + from.Format("2006-01-02")
	}
	if !to.IsZero() {
		name += "-sd-" + to.Format("2006-01-02")
	}
	audit.Record(h.DB, r, audit.Entry{Action: audit.ActivityExport, EntityType: "activity_log",
		Summary: fmt.Sprintf("Mengunduh log aktivitas sebagai CSV (%d baris).", len(items))})
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`.csv"`)
	_, _ = w.Write([]byte(b.String()))
}
