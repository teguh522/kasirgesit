package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"


	"kasirgesit/internal/audit"
	"kasirgesit/internal/httpx"
	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
)

// Kontrak: backend/doc/api.md (POST /api/sync/activity).

const (
	maxActivityEvents = 100
	maxReceiptNoLen   = 64
)

type activityEvent struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	At        string `json:"at"`
	UserID    string `json:"user_id"`
	ReceiptNo string `json:"receipt_no"`
}

type activityEventResult struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

// Activity menerima peristiwa yang terjadi di perangkat tanpa server (cetak ulang struk) dan mencatatnya.
func (h *Sync) Activity(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Events []activityEvent `json:"events"`
	}
	if !httpx.Decode(w, r, &req) {
		return
	}
	switch {
	case len(req.Events) == 0:
		httpx.Error(w, http.StatusBadRequest, "Tidak ada peristiwa yang dikirim.")
		return
	case len(req.Events) > maxActivityEvents:
		httpx.Error(w, http.StatusBadRequest, fmt.Sprintf("Terlalu banyak peristiwa dalam satu kiriman (maksimal %d). Kirim bertahap.", maxActivityEvents))
		return
	}
	c, _ := middleware.FromContext(r.Context())
	loc, err := time.LoadLocation(reportTZ)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
		return
	}

	roles := map[string]string{} // user_id -> peran ("" = bukan pengguna aktif usaha ini)
	roleOf := func(id string) string {
		if v, ok := roles[id]; ok {
			return v
		}
		var u models.User
		res := h.DB.Select("id", "role").Where("id = ? AND tenant_id = ? AND active = ?", id, c.TenantID, true).Limit(1).Find(&u)
		role := ""
		if res.Error == nil && res.RowsAffected > 0 {
			role = u.Role
		}
		roles[id] = role
		return role
	}

	results := make([]activityEventResult, 0, len(req.Events))
	for _, ev := range req.Events {
		res := activityEventResult{ID: ev.ID}
		ev.ReceiptNo = strings.TrimSpace(ev.ReceiptNo)
		at, atErr := time.Parse(time.RFC3339, ev.At)
		switch {
		case !validUUID(ev.ID):
			res.Status, res.Error = "rejected", "ID peristiwa tidak valid."
		case ev.Type != audit.ReceiptReprint:
			res.Status, res.Error = "rejected", "Jenis peristiwa tidak dikenal."
		case atErr != nil:
			res.Status, res.Error = "rejected", "Waktu peristiwa tidak valid."
		case ev.ReceiptNo == "" || len([]rune(ev.ReceiptNo)) > maxReceiptNoLen:
			res.Status, res.Error = "rejected", "Nomor struk wajib diisi (maksimal 64 karakter)."
		case !validUUID(ev.UserID) || roleOf(ev.UserID) == "":
			res.Status, res.Error = "rejected", "Pengguna tidak dikenal di usaha ini."
		default:
			id := strings.ToLower(ev.ID)
			created, err := audit.RecordAs(h.DB, audit.Actor{TenantID: c.TenantID, StoreID: c.StoreID, UserID: ev.UserID, Role: roleOf(ev.UserID)}, audit.Entry{
				Action: audit.ReceiptReprint, EntityType: "sale", EntityID: ev.ReceiptNo,
				Summary: fmt.Sprintf("Mencetak ulang struk %s (dicetak %s menurut perangkat).", ev.ReceiptNo, at.In(loc).Format("02/01/2006 15.04")),
			}, &id)
			switch {
			case err != nil:
				httpx.Error(w, http.StatusInternalServerError, "Gagal menyimpan log. Akan dicoba lagi.")
				return
			case created:
				res.Status = "created"
			default:
				res.Status = "duplicate"
			}
		}
		results = append(results, res)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"results": results})
}

