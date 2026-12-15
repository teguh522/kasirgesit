package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"kasirgesit/internal/audit"
	"kasirgesit/internal/httpx"
	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
)

// Kontrak lengkap: backend/doc/api.md (bagian Barang rusak/kedaluwarsa, tahap 22).

const (
	maxWriteoffReports = 100
	maxWriteoffQty     = 9999
	maxWriteoffList    = 200
)

var writeoffReasons = map[string]bool{"damaged": true, "expired": true, "other": true}

type Writeoffs struct {
	DB *gorm.DB
}

type writeoffInput struct {
	ID         string `json:"id"`
	ProductID  string `json:"product_id"`
	Qty        int    `json:"qty"`
	Reason     string `json:"reason"`
	Note       string `json:"note"`
	ReportedBy string `json:"reported_by"`
	ReportedAt string `json:"reported_at"`
}

type writeoffOut struct {
	ID           string     `json:"id"`
	Number       string     `json:"number"`
	ProductID    string     `json:"product_id"`
	Barcode      string     `json:"barcode"`
	Name         string     `json:"name"`
	Unit         string     `json:"unit"`
	Qty          int        `json:"qty"`
	ApprovedQty  *int       `json:"approved_qty"`
	Reason       string     `json:"reason"`
	Note         string     `json:"note"`
	Status       string     `json:"status"`
	ReportedBy   string     `json:"reported_by"`
	ReportedAt   time.Time  `json:"reported_at"`
	DecidedBy    string     `json:"decided_by"`
	DecidedAt    *time.Time `json:"decided_at"`
	DecisionNote string     `json:"decision_note"`
	UnitCost     int64      `json:"unit_cost"`
	Loss         int64      `json:"loss"`
	CreatedAt    time.Time  `json:"created_at"`
}

func (h *Writeoffs) fail(w http.ResponseWriter, err error) {
	var pe poErr
	switch {
	case errors.As(err, &pe):
		httpx.Error(w, pe.status, pe.msg)
	case errors.Is(err, gorm.ErrRecordNotFound):
		httpx.Error(w, http.StatusNotFound, "Laporan barang rusak tidak ditemukan. Muat ulang halaman lalu coba lagi.")
	default:
		log.Errorf("writeoffs: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
	}
}

// validate memeriksa field umum (id, produk, jumlah, alasan, catatan).
func (in *writeoffInput) validate() error {
	in.Note = strings.TrimSpace(in.Note)
	switch {
	case !validUUID(in.ID):
		return errors.New("ID laporan tidak valid.")
	case !validUUID(in.ProductID):
		return errors.New("Produk tidak valid.")
	case in.Qty < 1 || in.Qty > maxWriteoffQty:
		return fmt.Errorf("Jumlah harus bilangan bulat 1 sampai %d.", maxWriteoffQty)
	case !writeoffReasons[in.Reason]:
		return errors.New("Pilih alasan: rusak, kedaluwarsa, atau lainnya.")
	case len([]rune(in.Note)) > maxNoteLen:
		return fmt.Errorf("Catatan maksimal %d karakter.", maxNoteLen)
	}
	return nil
}

func writeoffNumber(tx *gorm.DB, store uint) (string, error) {
	loc, err := time.LoadLocation(reportTZ)
	if err != nil {
		return "", err
	}
	prefix := "WO-" + time.Now().In(loc).Format("20060102") + "-"
	var n int64
	if err := tx.Model(&models.StockWriteoff{}).Where("store_id = ? AND number LIKE ?", store, prefix+"%").Count(&n).Error; err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%04d", prefix, n+1), nil
}

func lockWriteoffNumbers(tx *gorm.DB, store uint) error {
	return tx.Exec("SELECT pg_advisory_xact_lock(?)", int64(22)<<32|int64(store)).Error
}

// createReport membuat laporan pending dalam satu transaksi. existed true bila id sudah ada di toko ini.
func (h *Writeoffs) createReport(tx *gorm.DB, store uint, in writeoffInput, reportedBy string, reportedAt time.Time) (models.StockWriteoff, bool, error) {
	var wo models.StockWriteoff
	if err := lockWriteoffNumbers(tx, store); err != nil {
		return wo, false, err
	}
	res := tx.Where("id = ?", in.ID).Limit(1).Find(&wo)
	if res.Error != nil {
		return wo, false, res.Error
	}
	if res.RowsAffected > 0 {
		if wo.StoreID != store {
			return wo, false, poErr{http.StatusConflict, "ID laporan sudah dipakai. Muat ulang halaman lalu coba lagi."}
		}
		return wo, true, nil
	}
	var p models.Product // soft delete: produk terhapus tidak ditemukan
	if err := tx.Where("id = ? AND store_id = ?", in.ProductID, store).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return wo, false, poErr{http.StatusUnprocessableEntity, "Produk tidak ditemukan atau sudah dihapus."}
		}
		return wo, false, err
	}
	number, err := writeoffNumber(tx, store)
	if err != nil {
		return wo, false, err
	}
	wo = models.StockWriteoff{
		ID: in.ID, StoreID: store, Number: number, ProductID: p.ID, Barcode: p.Barcode, Name: p.Name, Unit: p.Unit,
		Qty: in.Qty, Reason: in.Reason, Note: in.Note, Status: models.WriteoffPending, ReportedBy: reportedBy, ReportedAt: reportedAt,
	}
	return wo, false, tx.Create(&wo).Error
}

// approve menyetujui laporan pending: mengurangi stok dan mencatat kerugian. Memanggil di dalam transaksi.
func (h *Writeoffs) approve(tx *gorm.DB, store uint, wo *models.StockWriteoff, qty int, by, note string) error {
	var p models.Product
	// Unscoped: produk yang dihapus setelah dilaporkan tetap bisa dikeluarkan dari stok.
	if err := tx.Unscoped().Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND store_id = ?", wo.ProductID, store).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return poErr{http.StatusUnprocessableEntity, "Produk tidak ditemukan lagi. Hubungi admin."}
		}
		return err
	}
	if qty > p.Stock {
		return poErr{http.StatusUnprocessableEntity, fmt.Sprintf("Stok %s tinggal %d. Ubah jumlah atau lakukan stok opname.", p.Name, p.Stock)}
	}
	now := time.Now()
	if err := tx.Unscoped().Model(&models.Product{}).Where("id = ?", p.ID).
		Updates(map[string]any{"stock": gorm.Expr("stock - ?", qty), "updated_at": now}).Error; err != nil {
		return err
	}
	ref := wo.ID
	if err := tx.Create(&models.StockMovement{
		StoreID: store, ProductID: p.ID, QtyChange: -qty, Reason: models.ReasonWriteoff, RefID: &ref, Note: "Rusak/kedaluwarsa " + wo.Number,
	}).Error; err != nil {
		return err
	}
	wo.Status, wo.ApprovedQty, wo.UnitCost, wo.Loss = models.WriteoffApproved, &qty, p.CostPrice, int64(qty)*p.CostPrice
	wo.DecidedBy, wo.DecidedAt, wo.DecisionNote = &by, &now, note
	return tx.Save(wo).Error
}

func (h *Writeoffs) out(db *gorm.DB, rows []models.StockWriteoff) ([]writeoffOut, error) {
	ids := map[string]bool{}
	for _, r := range rows {
		ids[r.ReportedBy] = true
		if r.DecidedBy != nil {
			ids[*r.DecidedBy] = true
		}
	}
	names := map[string]string{}
	if len(ids) > 0 {
		list := make([]string, 0, len(ids))
		for id := range ids {
			if validUUID(id) {
				list = append(list, id)
			}
		}
		var us []models.User
		if len(list) > 0 {
			if err := db.Select("id", "name").Where("id IN ?", list).Find(&us).Error; err != nil {
				return nil, err
			}
		}
		for _, u := range us {
			names[u.ID] = u.Name
		}
	}
	out := make([]writeoffOut, len(rows))
	for i, r := range rows {
		o := writeoffOut{
			ID: r.ID, Number: r.Number, ProductID: r.ProductID, Barcode: r.Barcode, Name: r.Name, Unit: r.Unit, Qty: r.Qty,
			ApprovedQty: r.ApprovedQty, Reason: r.Reason, Note: r.Note, Status: r.Status, ReportedBy: names[r.ReportedBy],
			ReportedAt: r.ReportedAt, DecidedAt: r.DecidedAt, DecisionNote: r.DecisionNote, UnitCost: r.UnitCost, Loss: r.Loss, CreatedAt: r.CreatedAt,
		}
		if r.DecidedBy != nil {
			o.DecidedBy = names[*r.DecidedBy]
		}
		out[i] = o
	}
	return out, nil
}

// Report menerima laporan dari perangkat (kasir atau admin), pola POST /api/sync/activity. Tidak mengubah stok.
func (h *Writeoffs) Report(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Reports []writeoffInput `json:"reports"`
	}
	if !httpx.Decode(w, r, &req) {
		return
	}
	switch {
	case len(req.Reports) == 0:
		httpx.Error(w, http.StatusBadRequest, "Tidak ada laporan yang dikirim.")
		return
	case len(req.Reports) > maxWriteoffReports:
		httpx.Error(w, http.StatusBadRequest, fmt.Sprintf("Terlalu banyak laporan dalam satu kiriman (maksimal %d). Kirim bertahap.", maxWriteoffReports))
		return
	}
	c, _ := middleware.FromContext(r.Context())
	type result struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		Number string `json:"number,omitempty"`
		Error  string `json:"error,omitempty"`
	}
	active := map[string]string{} // user_id -> peran ("" = bukan pengguna aktif usaha ini)
	roleOf := func(id string) string {
		if v, ok := active[id]; ok {
			return v
		}
		var u models.User
		res := h.DB.Select("id", "role").Where("id = ? AND tenant_id = ? AND active = ?", id, c.TenantID, true).Limit(1).Find(&u)
		role := ""
		if res.Error == nil && res.RowsAffected > 0 {
			role = u.Role
		}
		active[id] = role
		return role
	}
	results := make([]result, 0, len(req.Reports))
	for _, in := range req.Reports {
		res := result{ID: in.ID}
		at, atErr := time.Parse(time.RFC3339, in.ReportedAt)
		if err := in.validate(); err != nil {
			res.Status, res.Error = "rejected", err.Error()
		} else if atErr != nil {
			res.Status, res.Error = "rejected", "Waktu laporan tidak valid."
		} else if !validUUID(in.ReportedBy) || roleOf(in.ReportedBy) == "" {
			res.Status, res.Error = "rejected", "Pelapor tidak dikenal di usaha ini."
		} else {
			var wo models.StockWriteoff
			var existed bool
			err := h.DB.Transaction(func(tx *gorm.DB) error {
				var e error
				wo, existed, e = h.createReport(tx, c.StoreID, in, strings.ToLower(in.ReportedBy), at)
				return e
			})
			var pe poErr
			switch {
			case errors.As(err, &pe):
				res.Status, res.Error = "rejected", pe.msg
			case err != nil:
				log.Errorf("writeoffs: sync: %v", err)
				res.Status, res.Error = "error", "Gangguan di server. Akan dicoba lagi."
			case existed:
				res.Status, res.Number = "duplicate", wo.Number
			default:
				res.Status, res.Number = "created", wo.Number
				audit.RecordAs(h.DB, audit.Actor{TenantID: c.TenantID, StoreID: c.StoreID, UserID: in.ReportedBy, Role: roleOf(in.ReportedBy)}, audit.Entry{
					Action: audit.WriteoffReport, EntityType: "stock_writeoff", EntityID: wo.ID,
					Summary: fmt.Sprintf("Melaporkan %s: %s, %d %s (%s).", wo.Number, wo.Name, wo.Qty, wo.Unit, reasonLabel(wo.Reason)),
				}, nil)
			}
		}
		results = append(results, res)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"results": results})
}

func reasonLabel(r string) string {
	switch r {
	case "damaged":
		return "rusak"
	case "expired":
		return "kedaluwarsa"
	}
	return "lainnya"
}

// Create: admin mencatat langsung (dibuat dan disetujui sekaligus).
func (h *Writeoffs) Create(w http.ResponseWriter, r *http.Request) {
	var in writeoffInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	if err := in.validate(); err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	c, _ := middleware.FromContext(r.Context())
	store := c.StoreID
	var wo models.StockWriteoff
	existed := false
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var e error
		wo, existed, e = h.createReport(tx, store, in, c.Subject, time.Now())
		if e != nil || existed {
			return e
		}
		return h.approve(tx, store, &wo, wo.Qty, c.Subject, "")
	})
	if err != nil {
		h.fail(w, err)
		return
	}
	status := http.StatusCreated
	if existed {
		status = http.StatusOK
	} else {
		audit.Record(h.DB, r, audit.Entry{Action: audit.WriteoffApprove, EntityType: "stock_writeoff", EntityID: wo.ID,
			Summary: fmt.Sprintf("Mencatat %s: %s, %d %s (%s), kerugian %s.", wo.Number, wo.Name, wo.Qty, wo.Unit, reasonLabel(wo.Reason), audit.Rp(wo.Loss))})
	}
	rows, err := h.out(h.DB, []models.StockWriteoff{wo})
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.JSON(w, status, rows[0])
}

func (h *Writeoffs) List(w http.ResponseWriter, r *http.Request) {
	store := storeID(r)
	q := r.URL.Query()
	tx := h.DB.Where("store_id = ?", store)
	if s := q.Get("status"); s != "" {
		if s != models.WriteoffPending && s != models.WriteoffApproved && s != models.WriteoffRejected {
			httpx.Error(w, http.StatusUnprocessableEntity, "Status tidak dikenal.")
			return
		}
		tx = tx.Where("status = ?", s)
	}
	if q.Get("from") != "" || q.Get("to") != "" {
		loc, err := time.LoadLocation(reportTZ)
		if err != nil {
			h.fail(w, err)
			return
		}
		_, _, start, end, ok := parseRange(w, r, loc)
		if !ok {
			return
		}
		tx = tx.Where("created_at >= ? AND created_at < ?", start, end)
	}
	if s := strings.TrimSpace(q.Get("q")); s != "" {
		like := "%" + escapeLike(strings.ToLower(s)) + "%"
		tx = tx.Where("(LOWER(number) LIKE ? ESCAPE '\\' OR LOWER(name) LIKE ? ESCAPE '\\' OR LOWER(barcode) LIKE ? ESCAPE '\\')", like, like, like)
	}
	var rows []models.StockWriteoff
	if err := tx.Order("created_at DESC, id").Limit(maxWriteoffList).Find(&rows).Error; err != nil {
		h.fail(w, err)
		return
	}
	var pending int64
	if err := h.DB.Model(&models.StockWriteoff{}).Where("store_id = ? AND status = ?", store, models.WriteoffPending).Count(&pending).Error; err != nil {
		h.fail(w, err)
		return
	}
	items, err := h.out(h.DB, rows)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"pending_count": pending, "items": items})
}

func (h *Writeoffs) lockPending(tx *gorm.DB, store uint, id string) (models.StockWriteoff, error) {
	var wo models.StockWriteoff
	if !validUUID(id) {
		return wo, gorm.ErrRecordNotFound
	}
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND store_id = ?", id, store).First(&wo).Error; err != nil {
		return wo, err
	}
	if wo.Status != models.WriteoffPending {
		return wo, poErr{http.StatusConflict, "Laporan ini sudah diputuskan. Muat ulang halaman."}
	}
	return wo, nil
}

func (h *Writeoffs) respond(w http.ResponseWriter, wo models.StockWriteoff) {
	rows, err := h.out(h.DB, []models.StockWriteoff{wo})
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, rows[0])
}

func (h *Writeoffs) Approve(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Qty  *int   `json:"qty"`
		Note string `json:"note"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	if len([]rune(in.Note)) > maxNoteLen {
		httpx.Error(w, http.StatusUnprocessableEntity, fmt.Sprintf("Catatan maksimal %d karakter.", maxNoteLen))
		return
	}
	c, _ := middleware.FromContext(r.Context())
	var wo models.StockWriteoff
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var e error
		if wo, e = h.lockPending(tx, c.StoreID, r.PathValue("id")); e != nil {
			return e
		}
		qty := wo.Qty
		if in.Qty != nil {
			qty = *in.Qty
		}
		if qty < 1 || qty > wo.Qty {
			return poErr{http.StatusUnprocessableEntity, fmt.Sprintf("Jumlah disetujui harus 1 sampai %d.", wo.Qty)}
		}
		return h.approve(tx, c.StoreID, &wo, qty, c.Subject, in.Note)
	})
	if err != nil {
		h.fail(w, err)
		return
	}
	audit.Record(h.DB, r, audit.Entry{Action: audit.WriteoffApprove, EntityType: "stock_writeoff", EntityID: wo.ID,
		Summary: fmt.Sprintf("Menyetujui %s: %s, %d dari %d %s, kerugian %s.", wo.Number, wo.Name, *wo.ApprovedQty, wo.Qty, wo.Unit, audit.Rp(wo.Loss))})
	h.respond(w, wo)
}

func (h *Writeoffs) Reject(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Note string `json:"note"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	if in.Note == "" || len([]rune(in.Note)) > maxNoteLen {
		httpx.Error(w, http.StatusUnprocessableEntity, fmt.Sprintf("Tulis alasan penolakan (maksimal %d karakter).", maxNoteLen))
		return
	}
	c, _ := middleware.FromContext(r.Context())
	var wo models.StockWriteoff
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var e error
		if wo, e = h.lockPending(tx, c.StoreID, r.PathValue("id")); e != nil {
			return e
		}
		now := time.Now()
		wo.Status, wo.DecidedBy, wo.DecidedAt, wo.DecisionNote = models.WriteoffRejected, &c.Subject, &now, in.Note
		return tx.Save(&wo).Error
	})
	if err != nil {
		h.fail(w, err)
		return
	}
	audit.Record(h.DB, r, audit.Entry{Action: audit.WriteoffReject, EntityType: "stock_writeoff", EntityID: wo.ID,
		Summary: fmt.Sprintf("Menolak %s: %s, %d %s. Alasan: %s.", wo.Number, wo.Name, wo.Qty, wo.Unit, in.Note)})
	h.respond(w, wo)
}
