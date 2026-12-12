package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm/clause"

	"kasirgesit/internal/httpx"
	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
)

// Kontrak lengkap: backend/doc/api.md (POST /api/sync/shifts).

const (
	maxShiftsPerRequest = 50
	maxNoteLen          = 200

	statusUpdated = "updated"
)

type shiftsRequest struct {
	DeviceID string       `json:"device_id"`
	Shifts   []shiftInput `json:"shifts"`
}

type shiftInput struct {
	ID           string  `json:"id"`
	CashierID    string  `json:"cashier_id"`
	OpenedAt     string  `json:"opened_at"`
	ClosedAt     *string `json:"closed_at"`
	OpeningCash  int64   `json:"opening_cash"`
	ExpectedCash *int64  `json:"expected_cash"`
	CountedCash  *int64  `json:"counted_cash"`
	Note         string  `json:"note"`
}

func (h *Sync) Shifts(w http.ResponseWriter, r *http.Request) {
	var req shiftsRequest
	if !httpx.Decode(w, r, &req) {
		return
	}
	req.DeviceID = strings.TrimSpace(req.DeviceID)
	switch {
	case req.DeviceID == "" || len(req.DeviceID) > 16:
		httpx.Error(w, http.StatusBadRequest, "Kode perangkat wajib diisi (maksimal 16 karakter).")
		return
	case len(req.Shifts) == 0:
		httpx.Error(w, http.StatusBadRequest, "Tidak ada shift yang dikirim.")
		return
	case len(req.Shifts) > maxShiftsPerRequest:
		httpx.Error(w, http.StatusBadRequest, fmt.Sprintf("Terlalu banyak shift dalam satu kiriman (maksimal %d). Kirim bertahap.", maxShiftsPerRequest))
		return
	}

	claims, _ := middleware.FromContext(r.Context())
	cashiers, err := h.cashierSet(claims.StoreID)
	if err != nil {
		log.Errorf("sync shift: gagal memuat kasir: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
		return
	}

	results := make([]saleResult, len(req.Shifts))
	for i := range req.Shifts {
		results[i] = h.processShift(claims.StoreID, claims.Subject, req.DeviceID, cashiers, req.Shifts[i])
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"results": results})
}

func (h *Sync) processShift(storeID uint, syncedBy, deviceID string, cashiers map[string]bool, in shiftInput) saleResult {
	res := saleResult{ID: in.ID}
	openedAt, closedAt, msg := validateShift(&in)
	if msg == "" && !cashiers[in.CashierID] {
		msg = "Kasir pada shift tidak dikenal di toko ini."
	}
	if msg != "" {
		res.Status, res.Error = statusRejected, msg
		return res
	}
	res.ID = in.ID

	status, err := h.saveShift(storeID, syncedBy, deviceID, openedAt, closedAt, in)
	var rej *rejectError
	switch {
	case err == nil:
		res.Status = status
	case errors.As(err, &rej):
		res.Status, res.Error = statusRejected, rej.msg
	default:
		log.Errorf("sync shift: gagal menyimpan %s: %v", in.ID, err)
		res.Status, res.Error = statusError, "Gangguan sementara di server. Shift akan dikirim ulang."
	}
	return res
}

func (h *Sync) saveShift(storeID uint, syncedBy, deviceID string, openedAt time.Time, closedAt *time.Time, in shiftInput) (string, error) {
	sh := models.Shift{
		ID: in.ID, StoreID: storeID, DeviceID: deviceID, CashierID: in.CashierID,
		OpenedAt: openedAt, ClosedAt: closedAt, OpeningCash: in.OpeningCash,
		ExpectedCash: in.ExpectedCash, CountedCash: in.CountedCash, Note: in.Note, SyncedBy: syncedBy,
	}
	ins := h.DB.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoNothing: true}).Create(&sh)
	if ins.Error != nil {
		return "", ins.Error
	}
	if ins.RowsAffected == 1 {
		return statusCreated, nil
	}

	// Sudah ada: hanya shift terbuka milik toko ini yang boleh ditutup. Yang tertutup tidak berubah.
	if closedAt != nil {
		up := h.DB.Model(&models.Shift{}).
			Where("id = ? AND store_id = ? AND closed_at IS NULL", in.ID, storeID).
			Updates(map[string]any{
				"closed_at": closedAt, "expected_cash": in.ExpectedCash, "counted_cash": in.CountedCash,
				"note": in.Note, "synced_by": syncedBy,
			})
		if up.Error != nil {
			return "", up.Error
		}
		if up.RowsAffected == 1 {
			return statusUpdated, nil
		}
	}
	var n int64
	if err := h.DB.Model(&models.Shift{}).Where("id = ? AND store_id = ?", in.ID, storeID).Count(&n).Error; err != nil {
		return "", err
	}
	if n == 0 {
		return "", reject("ID shift sudah dipakai di tempat lain.")
	}
	return statusDuplicate, nil
}

// validateShift memeriksa aturan di api.md dan menormalkan id. Mengembalikan pesan kosong bila valid.
func validateShift(in *shiftInput) (openedAt time.Time, closedAt *time.Time, msg string) {
	id, err := uuid.Parse(in.ID)
	if err != nil {
		return openedAt, nil, "ID shift tidak valid."
	}
	in.ID = id.String()
	cid, err := uuid.Parse(in.CashierID)
	if err != nil {
		return openedAt, nil, "ID kasir tidak valid."
	}
	in.CashierID = cid.String()

	openedAt, err = time.Parse(time.RFC3339, in.OpenedAt)
	if err != nil {
		return openedAt, nil, "Waktu buka shift tidak valid."
	}
	if !moneyOK(in.OpeningCash) {
		return openedAt, nil, "Modal awal tidak valid."
	}
	in.Note = strings.TrimSpace(in.Note)
	if len([]rune(in.Note)) > maxNoteLen {
		return openedAt, nil, fmt.Sprintf("Catatan shift maksimal %d karakter.", maxNoteLen)
	}

	set := 0
	for _, b := range []bool{in.ClosedAt != nil, in.ExpectedCash != nil, in.CountedCash != nil} {
		if b {
			set++
		}
	}
	switch set {
	case 0:
		return openedAt, nil, ""
	case 3:
	default:
		return openedAt, nil, "Data penutupan shift tidak lengkap."
	}
	t, err := time.Parse(time.RFC3339, *in.ClosedAt)
	if err != nil {
		return openedAt, nil, "Waktu tutup shift tidak valid."
	}
	if t.Before(openedAt) {
		return openedAt, nil, "Waktu tutup shift lebih awal dari waktu buka."
	}
	if !moneyOK(*in.ExpectedCash) || !moneyOK(*in.CountedCash) {
		return openedAt, nil, "Nilai uang pada penutupan shift tidak valid."
	}
	return openedAt, &t, ""
}
