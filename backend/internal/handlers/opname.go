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

// Kontrak lengkap: backend/doc/api.md (bagian Stok opname, tahap 10).

const (
	maxOpnameLines = 500  // baris per permintaan PUT items
	maxOpnameItems = 2000 // baris per opname
	maxOpnameQty   = 1_000_000
	maxOpnameList  = 200
)

type StockOpnames struct {
	DB *gorm.DB
}

type opnameLineInput struct {
	ProductID  string `json:"product_id"`
	CountedQty *int   `json:"counted_qty"`
}

type opnameItemsInput struct {
	Lines []opnameLineInput `json:"lines"`
}

type opnameCreateInput struct {
	Note string `json:"note"`
}

type opnameItemOut struct {
	ProductID  string    `json:"product_id"`
	Barcode    string    `json:"barcode"`
	Name       string    `json:"name"`
	Unit       string    `json:"unit"`
	CostPrice  int64     `json:"cost_price"`
	SystemQty  int       `json:"system_qty"`
	CountedQty int       `json:"counted_qty"`
	DiffQty    int       `json:"diff_qty"`
	DiffValue  int64     `json:"diff_value"`
	CountedAt  time.Time `json:"counted_at"`
}

type opnameSummary struct {
	ID          string     `json:"id"`
	Number      string     `json:"number"`
	Status      string     `json:"status"`
	Note        string     `json:"note"`
	ItemCount   int        `json:"item_count"`
	DiffQty     int64      `json:"diff_qty"`
	DiffValue   int64      `json:"diff_value"`
	ShortCount  int        `json:"short_count"`
	OverCount   int        `json:"over_count"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at"`
}

type opnameDetail struct {
	opnameSummary
	CreatedBy   string          `json:"created_by"`
	CompletedBy string          `json:"completed_by"`
	Items       []opnameItemOut `json:"items"`
}

var errOpnameChanged = poErr{http.StatusConflict, "Status opname sudah berubah. Muat ulang halaman."}

func (h *StockOpnames) fail(w http.ResponseWriter, err error) {
	var pe poErr
	switch {
	case errors.As(err, &pe):
		httpx.Error(w, pe.status, pe.msg)
	case errors.Is(err, gorm.ErrRecordNotFound):
		httpx.Error(w, http.StatusNotFound, "Opname tidak ditemukan. Muat ulang halaman lalu coba lagi.")
	default:
		log.Errorf("stock-opnames: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
	}
}

func opnameItemOf(it models.StockOpnameItem) opnameItemOut {
	d := it.CountedQty - it.SystemQty
	return opnameItemOut{
		ProductID: it.ProductID, Barcode: it.Barcode, Name: it.Name, Unit: it.Unit, CostPrice: it.CostPrice,
		SystemQty: it.SystemQty, CountedQty: it.CountedQty, DiffQty: d, DiffValue: int64(d) * it.CostPrice, CountedAt: it.CountedAt,
	}
}

func opnameSummaryOf(o models.StockOpname, items []models.StockOpnameItem) opnameSummary {
	s := opnameSummary{
		ID: o.ID, Number: o.Number, Status: o.Status, Note: o.Note, ItemCount: len(items),
		CreatedAt: o.CreatedAt, CompletedAt: o.CompletedAt,
	}
	for _, it := range items {
		d := it.CountedQty - it.SystemQty
		s.DiffQty += int64(d)
		s.DiffValue += int64(d) * it.CostPrice
		switch {
		case d < 0:
			s.ShortCount++
		case d > 0:
			s.OverCount++
		}
	}
	return s
}

func (h *StockOpnames) lock(tx *gorm.DB, store uint, id string) (models.StockOpname, error) {
	var o models.StockOpname
	if !validUUID(id) {
		return o, gorm.ErrRecordNotFound
	}
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND store_id = ?", id, store).First(&o).Error
	return o, err
}

func nextOpnameNumber(tx *gorm.DB, store uint) (string, error) {
	loc, err := time.LoadLocation(reportTZ)
	if err != nil {
		return "", err
	}
	prefix := "OP-" + time.Now().In(loc).Format("20060102") + "-"
	var n int64
	if err := tx.Model(&models.StockOpname{}).Where("store_id = ? AND number LIKE ?", store, prefix+"%").Count(&n).Error; err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%04d", prefix, n+1), nil
}

func (h *StockOpnames) detail(db *gorm.DB, store uint, id string) (opnameDetail, error) {
	var out opnameDetail
	var o models.StockOpname
	if !validUUID(id) {
		return out, gorm.ErrRecordNotFound
	}
	if err := db.Where("id = ? AND store_id = ?", id, store).First(&o).Error; err != nil {
		return out, err
	}
	var items []models.StockOpnameItem
	if err := db.Where("opname_id = ?", o.ID).Order("name, id").Find(&items).Error; err != nil {
		return out, err
	}
	userName := func(uid string) string {
		var n string
		if uid != "" {
			_ = db.Model(&models.User{}).Select("name").Where("id = ?", uid).Scan(&n).Error
		}
		return n
	}
	out.opnameSummary = opnameSummaryOf(o, items)
	out.CreatedBy = userName(o.CreatedBy)
	if o.CompletedBy != nil {
		out.CompletedBy = userName(*o.CompletedBy)
	}
	out.Items = make([]opnameItemOut, len(items))
	for i, it := range items {
		out.Items[i] = opnameItemOf(it)
	}
	return out, nil
}

func (h *StockOpnames) reply(w http.ResponseWriter, status int, store uint, id string, err error) {
	if err != nil {
		h.fail(w, err)
		return
	}
	d, err := h.detail(h.DB, store, id)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.JSON(w, status, d)
}

func (h *StockOpnames) List(w http.ResponseWriter, r *http.Request) {
	store := storeID(r)
	q := h.DB.Where("store_id = ?", store)
	if s := r.URL.Query().Get("status"); s != "" {
		switch s {
		case models.OpnameDraft, models.OpnameCompleted, models.OpnameCancelled:
			q = q.Where("status = ?", s)
		default:
			httpx.Error(w, http.StatusBadRequest, "Filter status tidak valid.")
			return
		}
	}
	var ops []models.StockOpname
	if err := q.Order("created_at DESC, id").Limit(maxOpnameList).Find(&ops).Error; err != nil {
		h.fail(w, err)
		return
	}
	out := make([]opnameSummary, 0, len(ops))
	if len(ops) > 0 {
		ids := make([]string, len(ops))
		for i, o := range ops {
			ids[i] = o.ID
		}
		var items []models.StockOpnameItem
		if err := h.DB.Where("opname_id IN ?", ids).Find(&items).Error; err != nil {
			h.fail(w, err)
			return
		}
		by := map[string][]models.StockOpnameItem{}
		for _, it := range items {
			by[it.OpnameID] = append(by[it.OpnameID], it)
		}
		for _, o := range ops {
			out = append(out, opnameSummaryOf(o, by[o.ID]))
		}
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *StockOpnames) Get(w http.ResponseWriter, r *http.Request) {
	d, err := h.detail(h.DB, storeID(r), r.PathValue("id"))
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, d)
}

func (h *StockOpnames) Create(w http.ResponseWriter, r *http.Request) {
	var in opnameCreateInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	if len([]rune(in.Note)) > maxNoteLen {
		httpx.Error(w, http.StatusUnprocessableEntity, fmt.Sprintf("Catatan maksimal %d karakter.", maxNoteLen))
		return
	}
	store := storeID(r)
	claims, _ := middleware.FromContext(r.Context())
	var o models.StockOpname
	var err error
	for attempt := 0; attempt < 5; attempt++ {
		err = h.DB.Transaction(func(tx *gorm.DB) error {
			// Kunci baris toko agar dua permintaan serentak tidak sama-sama lolos pemeriksaan "satu draf".
			var st models.Store
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").First(&st, store).Error; err != nil {
				return err
			}
			var open models.StockOpname
			switch err := tx.Where("store_id = ? AND status = ?", store, models.OpnameDraft).First(&open).Error; {
			case err == nil:
				return poErr{http.StatusConflict, fmt.Sprintf("Masih ada opname %s yang belum selesai. Lanjutkan atau batalkan dulu.", open.Number)}
			case !errors.Is(err, gorm.ErrRecordNotFound):
				return err
			}
			number, err := nextOpnameNumber(tx, store)
			if err != nil {
				return err
			}
			o = models.StockOpname{StoreID: store, Number: number, Status: models.OpnameDraft, Note: in.Note, CreatedBy: claims.Subject}
			return tx.Create(&o).Error
		})
		if !errors.Is(err, gorm.ErrDuplicatedKey) { // nomor bentrok: ulangi
			break
		}
	}
	h.reply(w, http.StatusCreated, store, o.ID, err)
}

func (h *StockOpnames) SaveItems(w http.ResponseWriter, r *http.Request) {
	var in opnameItemsInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	bad := func(msg string) { httpx.Error(w, http.StatusUnprocessableEntity, msg) }
	if len(in.Lines) == 0 || len(in.Lines) > maxOpnameLines {
		bad(fmt.Sprintf("Kirim 1 sampai %d produk yang dihitung.", maxOpnameLines))
		return
	}
	seen := map[string]bool{}
	ids := make([]string, 0, len(in.Lines))
	for i, l := range in.Lines {
		if !validUUID(l.ProductID) || seen[l.ProductID] || l.CountedQty == nil || *l.CountedQty < 0 || *l.CountedQty > maxOpnameQty {
			bad(fmt.Sprintf("Baris %d tidak valid. Jumlah fisik harus bilangan bulat 0 sampai %d dan produk tidak boleh kembar.", i+1, maxOpnameQty))
			return
		}
		seen[l.ProductID] = true
		ids = append(ids, l.ProductID)
	}

	store, id := storeID(r), r.PathValue("id")
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		o, err := h.lock(tx, store, id)
		if err != nil {
			return err
		}
		if o.Status != models.OpnameDraft {
			return poErr{http.StatusConflict, "Opname ini sudah selesai atau dibatalkan, jadi hitungan tidak bisa diubah. Muat ulang halaman."}
		}
		var prods []models.Product
		if err := tx.Where("store_id = ? AND id IN ?", store, ids).Find(&prods).Error; err != nil {
			return err
		}
		byID := make(map[string]models.Product, len(prods))
		for _, p := range prods {
			byID[p.ID] = p
		}
		var existing []string
		if err := tx.Model(&models.StockOpnameItem{}).Where("opname_id = ?", o.ID).Pluck("product_id", &existing).Error; err != nil {
			return err
		}
		have := make(map[string]bool, len(existing))
		for _, e := range existing {
			have[e] = true
		}
		now := time.Now()
		rows := make([]models.StockOpnameItem, 0, len(in.Lines))
		added := 0
		for _, l := range in.Lines {
			p, ok := byID[l.ProductID]
			if !ok {
				return poErr{http.StatusNotFound, "Ada produk yang tidak ditemukan. Mungkin sudah dihapus. Muat ulang halaman lalu coba lagi."}
			}
			if !have[p.ID] {
				added++
			}
			rows = append(rows, models.StockOpnameItem{
				OpnameID: o.ID, ProductID: p.ID, Barcode: p.Barcode, Name: p.Name, Unit: p.Unit, CostPrice: p.CostPrice,
				SystemQty: p.Stock, CountedQty: *l.CountedQty, CountedAt: now,
			})
		}
		if len(existing)+added > maxOpnameItems {
			return poErr{http.StatusUnprocessableEntity, fmt.Sprintf("Satu opname maksimal %d produk. Selesaikan opname ini lalu buat yang baru.", maxOpnameItems)}
		}
		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "opname_id"}, {Name: "product_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"barcode", "name", "unit", "cost_price", "system_qty", "counted_qty", "counted_at"}),
		}).Create(&rows).Error
	})
	h.reply(w, http.StatusOK, store, id, err)
}

func (h *StockOpnames) DeleteItem(w http.ResponseWriter, r *http.Request) {
	store, id, pid := storeID(r), r.PathValue("id"), r.PathValue("product_id")
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		o, err := h.lock(tx, store, id)
		if err != nil {
			return err
		}
		if o.Status != models.OpnameDraft {
			return poErr{http.StatusConflict, "Opname ini sudah selesai atau dibatalkan, jadi hitungan tidak bisa diubah. Muat ulang halaman."}
		}
		if !validUUID(pid) {
			return poErr{http.StatusNotFound, "Hitungan produk ini tidak ditemukan. Muat ulang halaman."}
		}
		res := tx.Where("opname_id = ? AND product_id = ?", o.ID, pid).Delete(&models.StockOpnameItem{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return poErr{http.StatusNotFound, "Hitungan produk ini tidak ditemukan. Muat ulang halaman."}
		}
		return nil
	})
	if err != nil {
		h.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *StockOpnames) Complete(w http.ResponseWriter, r *http.Request) {
	store, id := storeID(r), r.PathValue("id")
	claims, _ := middleware.FromContext(r.Context())
	number, counted, changed, net := "", 0, 0, 0
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		o, err := h.lock(tx, store, id)
		if err != nil {
			return err
		}
		if o.Status != models.OpnameDraft {
			return errOpnameChanged
		}
		number = o.Number
		var items []models.StockOpnameItem
		if err := tx.Where("opname_id = ?", o.ID).Find(&items).Error; err != nil {
			return err
		}
		if len(items) == 0 {
			return poErr{http.StatusUnprocessableEntity, "Belum ada produk yang dihitung."}
		}
		for _, it := range items {
			delta := it.CountedQty - it.SystemQty
			counted++
			if delta == 0 {
				continue
			}
			changed++
			net += delta
			// stock + delta (bukan stock = counted) agar penjualan yang tersinkron sejak produk dihitung tidak hilang.
			// Unscoped: produk yang dihapus setelah dihitung tetap disesuaikan.
			res := tx.Unscoped().Model(&models.Product{}).Where("id = ? AND store_id = ?", it.ProductID, store).
				Update("stock", gorm.Expr("stock + ?", delta))
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return poErr{http.StatusUnprocessableEntity, fmt.Sprintf("Produk %s tidak ditemukan lagi. Hapus hitungannya lalu coba lagi.", it.Name)}
			}
			ref := o.ID
			if err := tx.Create(&models.StockMovement{
				StoreID: store, ProductID: it.ProductID, QtyChange: delta, Reason: models.ReasonAdjustment, RefID: &ref, Note: o.Number,
			}).Error; err != nil {
				return err
			}
		}
		return tx.Model(&o).Updates(map[string]any{
			"status": models.OpnameCompleted, "completed_by": claims.Subject, "completed_at": time.Now(),
		}).Error
	})
	if err == nil {
		audit.Record(h.DB, r, audit.Entry{Action: audit.OpnameComplete, EntityType: "stock_opname", EntityID: id,
			Summary: fmt.Sprintf("Menyelesaikan opname %s: %d produk dihitung, %d berselisih, selisih bersih %+d.", number, counted, changed, net)})
	}
	h.reply(w, http.StatusOK, store, id, err)
}

func (h *StockOpnames) Cancel(w http.ResponseWriter, r *http.Request) {
	store, id := storeID(r), r.PathValue("id")
	number := ""
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		o, err := h.lock(tx, store, id)
		if err != nil {
			return err
		}
		if o.Status != models.OpnameDraft {
			return errOpnameChanged
		}
		number = o.Number
		return tx.Model(&o).Update("status", models.OpnameCancelled).Error
	})
	if err == nil {
		audit.Record(h.DB, r, audit.Entry{Action: audit.OpnameCancel, EntityType: "stock_opname", EntityID: id,
			Summary: "Membatalkan opname " + number + "."})
	}
	h.reply(w, http.StatusOK, store, id, err)
}
