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

// Kontrak lengkap: backend/doc/api.md (bagian Supplier dan PO, tahap 8).

const (
	maxPOItems    = 200
	maxPOQty      = 1_000_000
	maxPOUnitCost = int64(1_000_000_000)
	maxPOList     = 200
	poDateLayout  = "2006-01-02"
)

type PurchaseOrders struct {
	DB *gorm.DB
}

type poItemInput struct {
	ProductID string `json:"product_id"`
	Qty       int    `json:"qty"`
	UnitCost  *int64 `json:"unit_cost"`
}

type poInput struct {
	SupplierID   string        `json:"supplier_id"`
	ExpectedDate *string       `json:"expected_date"`
	Note         string        `json:"note"`
	Items        []poItemInput `json:"items"`
}

type poItemOut struct {
	ID          string `json:"id"`
	ProductID   string `json:"product_id"`
	Barcode     string `json:"barcode"`
	Name        string `json:"name"`
	Unit        string `json:"unit"`
	QtyOrdered  int    `json:"qty_ordered"`
	QtyReceived int    `json:"qty_received"`
	UnitCost    int64  `json:"unit_cost"`
	LineTotal   int64  `json:"line_total"`
}

type poSummary struct {
	ID           string     `json:"id"`
	Number       string     `json:"number"`
	SupplierID   string     `json:"supplier_id"`
	SupplierName string     `json:"supplier_name"`
	Status       string     `json:"status"`
	ExpectedDate *string    `json:"expected_date"`
	Note         string     `json:"note"`
	Total        int64      `json:"total"`
	ItemCount    int        `json:"item_count"`
	QtyOrdered   int        `json:"qty_ordered"`
	QtyReceived  int        `json:"qty_received"`
	CreatedAt    time.Time  `json:"created_at"`
	OrderedAt    *time.Time `json:"ordered_at"`
	CompletedAt  *time.Time `json:"completed_at"`
}

type poDetail struct {
	poSummary
	CreatedBy string      `json:"created_by"`
	Items     []poItemOut `json:"items"`
}

// poErr: galat bisnis dengan status HTTP dan pesan Indonesia.
type poErr struct {
	status int
	msg    string
}

func (e poErr) Error() string { return e.msg }

func (h *PurchaseOrders) fail(w http.ResponseWriter, err error) {
	var pe poErr
	switch {
	case errors.As(err, &pe):
		httpx.Error(w, pe.status, pe.msg)
	case errors.Is(err, gorm.ErrRecordNotFound):
		httpx.Error(w, http.StatusNotFound, "Pesanan pembelian tidak ditemukan. Muat ulang halaman lalu coba lagi.")
	default:
		log.Errorf("purchase-orders: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
	}
}

var errStatusChanged = poErr{http.StatusConflict, "Status PO sudah berubah. Muat ulang halaman."}

func summaryOf(po models.PurchaseOrder, supplierName string, items []models.PurchaseOrderItem) poSummary {
	s := poSummary{
		ID: po.ID, Number: po.Number, SupplierID: po.SupplierID, SupplierName: supplierName, Status: po.Status,
		Note: po.Note, Total: po.Total, ItemCount: len(items), CreatedAt: po.CreatedAt, OrderedAt: po.OrderedAt, CompletedAt: po.CompletedAt,
	}
	if po.ExpectedDate != nil {
		d := po.ExpectedDate.Format(poDateLayout)
		s.ExpectedDate = &d
	}
	for _, it := range items {
		s.QtyOrdered += it.QtyOrdered
		s.QtyReceived += it.QtyReceived
	}
	return s
}

// validate memeriksa isian PO dan mengembalikan tanggal perkiraan tiba (bila ada).
func (in *poInput) validate() (*time.Time, error) {
	in.Note = strings.TrimSpace(in.Note)
	bad := func(msg string) (*time.Time, error) { return nil, poErr{http.StatusUnprocessableEntity, msg} }
	switch {
	case !validUUID(in.SupplierID):
		return bad("Pilih supplier terlebih dahulu.")
	case len([]rune(in.Note)) > maxNoteLen:
		return bad(fmt.Sprintf("Catatan maksimal %d karakter.", maxNoteLen))
	case len(in.Items) == 0:
		return bad("Tambahkan minimal satu barang ke PO.")
	case len(in.Items) > maxPOItems:
		return bad(fmt.Sprintf("Satu PO maksimal %d barang. Pecah menjadi beberapa PO.", maxPOItems))
	}
	seen := map[string]bool{}
	for i, it := range in.Items {
		n := i + 1
		switch {
		case !validUUID(it.ProductID):
			return bad(fmt.Sprintf("Barang pada baris %d tidak valid. Pilih ulang produknya.", n))
		case seen[it.ProductID]:
			return bad(fmt.Sprintf("Produk pada baris %d sudah ada di PO ini. Gabungkan jumlahnya dalam satu baris.", n))
		case it.Qty < 1 || it.Qty > maxPOQty:
			return bad(fmt.Sprintf("Jumlah pada baris %d harus bilangan bulat 1 sampai %d.", n, maxPOQty))
		case it.UnitCost == nil || *it.UnitCost < 0 || *it.UnitCost > maxPOUnitCost:
			return bad(fmt.Sprintf("Harga beli pada baris %d harus 0 sampai %d rupiah.", n, maxPOUnitCost))
		}
		seen[it.ProductID] = true
	}
	if in.ExpectedDate == nil || strings.TrimSpace(*in.ExpectedDate) == "" {
		return nil, nil
	}
	d, err := time.Parse(poDateLayout, strings.TrimSpace(*in.ExpectedDate))
	if err != nil {
		return bad("Perkiraan tiba tidak valid. Gunakan format TTTT-BB-HH, misalnya 2026-12-15.")
	}
	return &d, nil
}

// resolve memastikan supplier aktif milik toko dan semua produk ada, lalu membangun baris PO.
func (h *PurchaseOrders) resolve(tx *gorm.DB, store uint, in *poInput) ([]models.PurchaseOrderItem, int64, error) {
	var sup models.Supplier
	if err := tx.Where("id = ? AND store_id = ?", in.SupplierID, store).First(&sup).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, poErr{http.StatusNotFound, "Supplier tidak ditemukan. Muat ulang halaman lalu pilih lagi."}
		}
		return nil, 0, err
	}
	if !sup.Active {
		return nil, 0, poErr{http.StatusUnprocessableEntity, "Supplier ini nonaktif. Aktifkan dulu atau pilih supplier lain."}
	}
	ids := make([]string, len(in.Items))
	for i, it := range in.Items {
		ids[i] = it.ProductID
	}
	var prods []models.Product
	if err := tx.Where("store_id = ? AND id IN ?", store, ids).Find(&prods).Error; err != nil {
		return nil, 0, err
	}
	byID := make(map[string]models.Product, len(prods))
	for _, p := range prods {
		byID[p.ID] = p
	}
	items := make([]models.PurchaseOrderItem, 0, len(in.Items))
	var total int64
	for i, it := range in.Items {
		p, ok := byID[it.ProductID]
		if !ok {
			return nil, 0, poErr{http.StatusUnprocessableEntity, fmt.Sprintf("Produk pada baris %d tidak ditemukan. Mungkin sudah dihapus; muat ulang daftar produk.", i+1)}
		}
		line := int64(it.Qty) * *it.UnitCost
		total += line
		items = append(items, models.PurchaseOrderItem{
			ProductID: p.ID, Barcode: p.Barcode, Name: p.Name, Unit: p.Unit,
			QtyOrdered: it.Qty, UnitCost: *it.UnitCost, LineTotal: line,
		})
	}
	return items, total, nil
}

func (h *PurchaseOrders) lock(tx *gorm.DB, store uint, id string) (models.PurchaseOrder, error) {
	var po models.PurchaseOrder
	if !validUUID(id) {
		return po, gorm.ErrRecordNotFound
	}
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND store_id = ?", id, store).First(&po).Error
	return po, err
}

func nextNumber(tx *gorm.DB, store uint) (string, error) {
	loc, err := time.LoadLocation(reportTZ)
	if err != nil {
		return "", err
	}
	prefix := "PO-" + time.Now().In(loc).Format("20060102") + "-"
	var n int64
	if err := tx.Model(&models.PurchaseOrder{}).Where("store_id = ? AND number LIKE ?", store, prefix+"%").Count(&n).Error; err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%04d", prefix, n+1), nil
}

func (h *PurchaseOrders) detail(db *gorm.DB, store uint, id string) (poDetail, error) {
	var out poDetail
	var po models.PurchaseOrder
	if !validUUID(id) {
		return out, gorm.ErrRecordNotFound
	}
	if err := db.Where("id = ? AND store_id = ?", id, store).First(&po).Error; err != nil {
		return out, err
	}
	var items []models.PurchaseOrderItem
	if err := db.Where("purchase_order_id = ?", po.ID).Order("name, id").Find(&items).Error; err != nil {
		return out, err
	}
	var supName, byName string
	_ = db.Unscoped().Model(&models.Supplier{}).Select("name").Where("id = ?", po.SupplierID).Scan(&supName).Error
	if po.CreatedBy != "" {
		_ = db.Model(&models.User{}).Select("name").Where("id = ?", po.CreatedBy).Scan(&byName).Error
	}
	out.poSummary = summaryOf(po, supName, items)
	out.CreatedBy = byName
	out.Items = make([]poItemOut, len(items))
	for i, it := range items {
		out.Items[i] = poItemOut{it.ID, it.ProductID, it.Barcode, it.Name, it.Unit, it.QtyOrdered, it.QtyReceived, it.UnitCost, it.LineTotal}
	}
	return out, nil
}

func (h *PurchaseOrders) reply(w http.ResponseWriter, status int, store uint, id string, err error) {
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

func (h *PurchaseOrders) List(w http.ResponseWriter, r *http.Request) {
	store := storeID(r)
	q := h.DB.Where("store_id = ?", store)
	if s := r.URL.Query().Get("status"); s != "" {
		q = q.Where("status = ?", s)
	}
	if s := r.URL.Query().Get("supplier_id"); s != "" {
		if !validUUID(s) {
			httpx.Error(w, http.StatusBadRequest, "Filter supplier tidak valid.")
			return
		}
		q = q.Where("supplier_id = ?", s)
	}
	if s := strings.TrimSpace(r.URL.Query().Get("q")); s != "" {
		like := "%" + escapeLike(strings.ToLower(s)) + "%"
		q = q.Where("(LOWER(number) LIKE ? ESCAPE '\\' OR supplier_id IN (SELECT id FROM suppliers WHERE store_id = ? AND LOWER(name) LIKE ? ESCAPE '\\'))", like, store, like)
	}
	var pos []models.PurchaseOrder
	if err := q.Order("created_at DESC, id").Limit(maxPOList).Find(&pos).Error; err != nil {
		h.fail(w, err)
		return
	}
	out := make([]poSummary, 0, len(pos))
	if len(pos) > 0 {
		ids, supIDs := make([]string, len(pos)), make([]string, 0, len(pos))
		for i, p := range pos {
			ids[i] = p.ID
			supIDs = append(supIDs, p.SupplierID)
		}
		var items []models.PurchaseOrderItem
		if err := h.DB.Where("purchase_order_id IN ?", ids).Find(&items).Error; err != nil {
			h.fail(w, err)
			return
		}
		byPO := map[string][]models.PurchaseOrderItem{}
		for _, it := range items {
			byPO[it.PurchaseOrderID] = append(byPO[it.PurchaseOrderID], it)
		}
		var sups []models.Supplier
		if err := h.DB.Unscoped().Select("id", "name").Where("id IN ?", supIDs).Find(&sups).Error; err != nil {
			h.fail(w, err)
			return
		}
		names := map[string]string{}
		for _, s := range sups {
			names[s.ID] = s.Name
		}
		for _, p := range pos {
			out = append(out, summaryOf(p, names[p.SupplierID], byPO[p.ID]))
		}
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *PurchaseOrders) Get(w http.ResponseWriter, r *http.Request) {
	d, err := h.detail(h.DB, storeID(r), r.PathValue("id"))
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, d)
}

func (h *PurchaseOrders) Create(w http.ResponseWriter, r *http.Request) {
	var in poInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	expected, err := in.validate()
	if err != nil {
		h.fail(w, err)
		return
	}
	store := storeID(r)
	claims, _ := middleware.FromContext(r.Context())
	var po models.PurchaseOrder
	for attempt := 0; attempt < 5; attempt++ {
		err = h.DB.Transaction(func(tx *gorm.DB) error {
			items, total, err := h.resolve(tx, store, &in)
			if err != nil {
				return err
			}
			number, err := nextNumber(tx, store)
			if err != nil {
				return err
			}
			po = models.PurchaseOrder{
				StoreID: store, Number: number, SupplierID: in.SupplierID, Status: models.POStatusDraft,
				ExpectedDate: expected, Note: in.Note, Total: total, CreatedBy: claims.Subject,
			}
			if err := tx.Create(&po).Error; err != nil {
				return err
			}
			for i := range items {
				items[i].PurchaseOrderID = po.ID
			}
			return tx.Create(&items).Error
		})
		if !errors.Is(err, gorm.ErrDuplicatedKey) { // nomor bentrok dengan permintaan serentak: ulangi
			break
		}
	}
	h.reply(w, http.StatusCreated, store, po.ID, err)
}

func (h *PurchaseOrders) Update(w http.ResponseWriter, r *http.Request) {
	var in poInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	expected, err := in.validate()
	if err != nil {
		h.fail(w, err)
		return
	}
	store, id := storeID(r), r.PathValue("id")
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		po, err := h.lock(tx, store, id)
		if err != nil {
			return err
		}
		if po.Status != models.POStatusDraft {
			return poErr{http.StatusConflict, "PO yang sudah dipesan tidak bisa diubah. Muat ulang halaman."}
		}
		items, total, err := h.resolve(tx, store, &in)
		if err != nil {
			return err
		}
		if err := tx.Where("purchase_order_id = ?", po.ID).Delete(&models.PurchaseOrderItem{}).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].PurchaseOrderID = po.ID
		}
		if err := tx.Create(&items).Error; err != nil {
			return err
		}
		return tx.Model(&po).Updates(map[string]any{
			"supplier_id": in.SupplierID, "expected_date": expected, "note": in.Note, "total": total,
		}).Error
	})
	h.reply(w, http.StatusOK, store, id, err)
}

// transition mengunci PO, memastikan statusnya salah satu dari from, lalu menjalankan apply.
func (h *PurchaseOrders) transition(w http.ResponseWriter, r *http.Request, action, verb string, from []string, msg string, apply func(tx *gorm.DB, po *models.PurchaseOrder) error) {
	store, id := storeID(r), r.PathValue("id")
	number := ""
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		po, err := h.lock(tx, store, id)
		if err != nil {
			return err
		}
		number = po.Number
		ok := false
		for _, s := range from {
			ok = ok || po.Status == s
		}
		if !ok {
			if msg != "" {
				return poErr{http.StatusConflict, msg}
			}
			return errStatusChanged
		}
		return apply(tx, &po)
	})
	if err == nil {
		audit.Record(h.DB, r, audit.Entry{Action: action, EntityType: "purchase_order", EntityID: id, Summary: verb + " PO " + number + "."})
	}
	h.reply(w, http.StatusOK, store, id, err)
}

func (h *PurchaseOrders) Order(w http.ResponseWriter, r *http.Request) {
	h.transition(w, r, audit.POOrder, "Memesan", []string{models.POStatusDraft}, "", func(tx *gorm.DB, po *models.PurchaseOrder) error {
		return tx.Model(po).Updates(map[string]any{"status": models.POStatusOrdered, "ordered_at": time.Now()}).Error
	})
}

func (h *PurchaseOrders) Cancel(w http.ResponseWriter, r *http.Request) {
	h.transition(w, r, audit.POCancel, "Membatalkan", []string{models.POStatusDraft, models.POStatusOrdered},
		"PO ini sudah ada barang yang diterima atau sudah selesai, jadi tidak bisa dibatalkan. Gunakan Selesaikan bila sisa barang tidak akan datang.",
		func(tx *gorm.DB, po *models.PurchaseOrder) error {
			return tx.Model(po).Updates(map[string]any{"status": models.POStatusCancelled, "completed_at": time.Now()}).Error
		})
}

func (h *PurchaseOrders) Close(w http.ResponseWriter, r *http.Request) {
	h.transition(w, r, audit.POClose, "Menyelesaikan", []string{models.POStatusPartial}, "", func(tx *gorm.DB, po *models.PurchaseOrder) error {
		return tx.Model(po).Updates(map[string]any{"status": models.POStatusReceived, "completed_at": time.Now()}).Error
	})
}

type receiveInput struct {
	Items []struct {
		ItemID string `json:"item_id"`
		Qty    int    `json:"qty"`
	} `json:"items"`
	Note string `json:"note"`
}

func (h *PurchaseOrders) Receive(w http.ResponseWriter, r *http.Request) {
	var in receiveInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	bad := func(msg string) { httpx.Error(w, http.StatusUnprocessableEntity, msg) }
	switch {
	case len(in.Items) == 0 || len(in.Items) > maxPOItems:
		bad("Isi jumlah barang yang diterima minimal pada satu baris.")
		return
	case len([]rune(in.Note)) > maxNoteLen:
		bad(fmt.Sprintf("Catatan maksimal %d karakter.", maxNoteLen))
		return
	}
	seen := map[string]bool{}
	for i, it := range in.Items {
		if !validUUID(it.ItemID) || seen[it.ItemID] || it.Qty < 1 || it.Qty > maxPOQty {
			bad(fmt.Sprintf("Baris %d tidak valid. Jumlah diterima harus bilangan bulat 1 sampai %d dan barang tidak boleh kembar.", i+1, maxPOQty))
			return
		}
		seen[it.ItemID] = true
	}

	store, id := storeID(r), r.PathValue("id")
	number, totalQty := "", 0
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		po, err := h.lock(tx, store, id)
		if err != nil {
			return err
		}
		number = po.Number
		if po.Status != models.POStatusOrdered && po.Status != models.POStatusPartial {
			return poErr{http.StatusConflict, "PO ini belum dipesan atau sudah selesai, jadi barang tidak bisa diterima. Muat ulang halaman."}
		}
		var items []models.PurchaseOrderItem
		if err := tx.Where("purchase_order_id = ?", po.ID).Find(&items).Error; err != nil {
			return err
		}
		byID := make(map[string]models.PurchaseOrderItem, len(items))
		for _, it := range items {
			byID[it.ID] = it
		}
		note := "PO " + po.Number
		if in.Note != "" {
			note += ": " + in.Note
		}
		for _, line := range in.Items {
			it, ok := byID[line.ItemID]
			if !ok {
				return poErr{http.StatusUnprocessableEntity, "Ada barang yang tidak termasuk PO ini. Muat ulang halaman lalu coba lagi."}
			}
			if left := it.QtyOrdered - it.QtyReceived; line.Qty > left {
				return poErr{http.StatusUnprocessableEntity, fmt.Sprintf("Jumlah diterima melebihi sisa pesanan: %s, sisa %d.", it.Name, left)}
			}
			if err := tx.Model(&models.PurchaseOrderItem{}).Where("id = ?", it.ID).
				Update("qty_received", gorm.Expr("qty_received + ?", line.Qty)).Error; err != nil {
				return err
			}
			// Unscoped: produk yang dihapus setelah PO dibuat tetap menerima stok agar PO bisa diselesaikan.
			res := tx.Unscoped().Model(&models.Product{}).Where("id = ? AND store_id = ?", it.ProductID, store).
				Updates(map[string]any{"stock": gorm.Expr("stock + ?", line.Qty), "cost_price": it.UnitCost})
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return poErr{http.StatusUnprocessableEntity, fmt.Sprintf("Produk %s tidak ditemukan lagi. Hubungi admin.", it.Name)}
			}
			totalQty += line.Qty
			ref := po.ID
			if err := tx.Create(&models.StockMovement{
				StoreID: store, ProductID: it.ProductID, QtyChange: line.Qty, Reason: models.ReasonRestock, RefID: &ref, Note: note,
			}).Error; err != nil {
				return err
			}
		}
		var left int64
		if err := tx.Model(&models.PurchaseOrderItem{}).Where("purchase_order_id = ?", po.ID).
			Select("COALESCE(SUM(qty_ordered - qty_received), 0)").Scan(&left).Error; err != nil {
			return err
		}
		set := map[string]any{"status": models.POStatusPartial}
		if left == 0 {
			set = map[string]any{"status": models.POStatusReceived, "completed_at": time.Now()}
		}
		return tx.Model(&po).Updates(set).Error
	})
	if err == nil {
		audit.Record(h.DB, r, audit.Entry{Action: audit.POReceive, EntityType: "purchase_order", EntityID: id,
			Summary: fmt.Sprintf("Menerima barang PO %s: %d pcs dari %d baris.", number, totalQty, len(in.Items))})
	}
	h.reply(w, http.StatusOK, store, id, err)
}
