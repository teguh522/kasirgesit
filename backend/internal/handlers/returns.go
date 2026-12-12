package handlers

import (
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"sort"
	"strconv"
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

// Kontrak lengkap: backend/doc/api.md (bagian Retur penjualan, tahap 11).

const (
	maxReturnLines = 200
	maxReturnList  = 200
	maxSalesList   = 100
)

type Returns struct {
	DB *gorm.DB
}

// ---- nilai retur ----

// netAmounts membagi diskon transaksi ke baris struk sebanding line_total (metode sisa terbesar)
// sehingga jumlah bagian = diskon persis. Hasil: net per baris (line_total - bagian), jumlahnya = total struk.
func netAmounts(items []models.SaleItem, discount int64) map[string]int64 {
	net := make(map[string]int64, len(items))
	var subtotal int64
	for _, it := range items {
		subtotal += it.LineTotal
	}
	if subtotal <= 0 || discount <= 0 {
		for _, it := range items {
			net[it.ID] = it.LineTotal
		}
		return net
	}
	type part struct {
		id    string
		share int64
		rem   int64
	}
	parts := make([]part, len(items))
	var given int64
	S, D := big.NewInt(subtotal), big.NewInt(discount)
	for i, it := range items {
		p := new(big.Int).Mul(D, big.NewInt(it.LineTotal))
		q, r := new(big.Int).QuoRem(p, S, new(big.Int))
		parts[i] = part{id: it.ID, share: q.Int64(), rem: r.Int64()}
		given += parts[i].share
	}
	sort.Slice(parts, func(a, b int) bool {
		if parts[a].rem != parts[b].rem {
			return parts[a].rem > parts[b].rem
		}
		return parts[a].id < parts[b].id
	})
	for i := int64(0); i < discount-given && int(i) < len(parts); i++ {
		parts[i].share++
	}
	share := make(map[string]int64, len(parts))
	for _, p := range parts {
		share[p.id] = p.share
	}
	for _, it := range items {
		net[it.ID] = it.LineTotal - share[it.ID]
	}
	return net
}

// refundFor: nilai retur q unit setelah p unit diretur sebelumnya dari baris berjumlah total, net = nilai bersih baris.
func refundFor(net int64, total, p, q int) int64 {
	if total <= 0 {
		return 0
	}
	c := func(r int) int64 { return net * int64(r) / int64(total) } // net <= 1e12, r <= 9999: muat di int64
	return c(p+q) - c(p)
}

// ---- bentuk keluaran ----

type returnSummary struct {
	ID        string    `json:"id"`
	Number    string    `json:"number"`
	SaleID    string    `json:"sale_id"`
	ReceiptNo string    `json:"receipt_no"`
	Method    string    `json:"method"`
	Total     int64     `json:"total"`
	ItemCount int       `json:"item_count"`
	Qty       int       `json:"qty"`
	Reason    string    `json:"reason"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

type returnItemOut struct {
	SaleItemID string `json:"sale_item_id"`
	ProductID  string `json:"product_id"`
	Barcode    string `json:"barcode"`
	Name       string `json:"name"`
	Qty        int    `json:"qty"`
	UnitPrice  int64  `json:"unit_price"`
	Amount     int64  `json:"amount"`
	CostPrice  int64  `json:"cost_price"`
	Restock    bool   `json:"restock"`
}

type returnDetail struct {
	returnSummary
	ShiftID *string         `json:"shift_id"`
	Items   []returnItemOut `json:"items"`
}

type saleItemOut struct {
	ID           string `json:"id"`
	ProductID    string `json:"product_id"`
	Barcode      string `json:"barcode"`
	Name         string `json:"name"`
	Qty          int    `json:"qty"`
	UnitPrice    int64  `json:"unit_price"`
	LineTotal    int64  `json:"line_total"`
	NetAmount    int64  `json:"net_amount"`
	ReturnedQty  int    `json:"returned_qty"`
	RemainingQty int    `json:"remaining_qty"`
}

type saleDetail struct {
	ID          string          `json:"id"`
	ReceiptNo   string          `json:"receipt_no"`
	SoldAt      time.Time       `json:"sold_at"`
	Subtotal    int64           `json:"subtotal"`
	Discount    int64           `json:"discount"`
	Total       int64           `json:"total"`
	CashierName string          `json:"cashier_name"`
	Method      string          `json:"method"`
	Items       []saleItemOut   `json:"items"`
	Returns     []returnSummary `json:"returns"`
}

type saleRow struct {
	ID            string    `json:"id"`
	ReceiptNo     string    `json:"receipt_no"`
	SoldAt        time.Time `json:"sold_at"`
	Total         int64     `json:"total"`
	CashierName   string    `json:"cashier_name"`
	Method        string    `json:"method"`
	ReturnedTotal int64     `json:"returned_total"`
	FullyReturned bool      `json:"fully_returned"`
	Qty           int64     `json:"-"`
	ReturnedQty   int64     `json:"-"`
}

func (h *Returns) fail(w http.ResponseWriter, err error) {
	var pe poErr
	switch {
	case errors.As(err, &pe):
		httpx.Error(w, pe.status, pe.msg)
	case errors.Is(err, gorm.ErrRecordNotFound):
		httpx.Error(w, http.StatusNotFound, "Data tidak ditemukan. Muat ulang halaman lalu coba lagi.")
	default:
		log.Errorf("returns: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
	}
}

// ---- pembacaan ----

func (h *Returns) payMethod(db *gorm.DB, saleID string) (string, error) {
	var m string
	err := db.Model(&models.Payment{}).Select("method").Where("sale_id = ?", saleID).Order("amount DESC, id").Limit(1).Scan(&m).Error
	if err == nil && m == "" {
		m = models.PayCash
	}
	return m, err
}

func (h *Returns) returnedBy(db *gorm.DB, store uint, itemIDs []string) (map[string]int, error) {
	out := map[string]int{}
	if len(itemIDs) == 0 {
		return out, nil
	}
	var rows []struct {
		SaleItemID string
		Qty        int
	}
	err := db.Model(&models.SaleReturnItem{}).Select("sale_item_id, COALESCE(SUM(qty),0) AS qty").
		Where("store_id = ? AND sale_item_id IN ?", store, itemIDs).Group("sale_item_id").Scan(&rows).Error
	for _, r := range rows {
		out[r.SaleItemID] = r.Qty
	}
	return out, err
}

func (h *Returns) summaries(db *gorm.DB, store uint, cond string, limit int, args ...any) ([]returnSummary, error) {
	out := []returnSummary{}
	all := append([]any{store}, args...)
	all = append(all, limit)
	err := db.Raw(`SELECT r.id AS id, r.number AS number, r.sale_id AS sale_id, r.receipt_no AS receipt_no, r.method AS method,
			r.total AS total, r.reason AS reason, COALESCE(u.name, '') AS created_by, r.created_at AS created_at,
			(SELECT COUNT(*) FROM sale_return_items i WHERE i.return_id = r.id) AS item_count,
			(SELECT COALESCE(SUM(i.qty), 0) FROM sale_return_items i WHERE i.return_id = r.id) AS qty
		FROM sale_returns r LEFT JOIN users u ON u.id = r.created_by
		WHERE r.store_id = ? `+cond+` ORDER BY r.created_at DESC, r.id LIMIT ?`, all...).Scan(&out).Error
	return out, err
}

func (h *Returns) returnDetail(db *gorm.DB, store uint, id string) (returnDetail, error) {
	var out returnDetail
	if !validUUID(id) {
		return out, gorm.ErrRecordNotFound
	}
	list, err := h.summaries(db, store, "AND r.id = ?", 1, id)
	if err != nil {
		return out, err
	}
	if len(list) == 0 {
		return out, gorm.ErrRecordNotFound
	}
	var sr models.SaleReturn
	if err := db.Select("shift_id").Where("id = ? AND store_id = ?", id, store).First(&sr).Error; err != nil {
		return out, err
	}
	var items []models.SaleReturnItem
	if err := db.Where("return_id = ?", id).Order("name, id").Find(&items).Error; err != nil {
		return out, err
	}
	out.returnSummary, out.ShiftID = list[0], sr.ShiftID
	out.Items = make([]returnItemOut, len(items))
	for i, it := range items {
		out.Items[i] = returnItemOut{it.SaleItemID, it.ProductID, it.Barcode, it.Name, it.Qty, it.UnitPrice, it.Amount, it.CostPrice, it.Restock}
	}
	return out, nil
}

func (h *Returns) saleDetail(db *gorm.DB, store uint, id string) (saleDetail, error) {
	var out saleDetail
	if !validUUID(id) {
		return out, gorm.ErrRecordNotFound
	}
	var s models.Sale
	if err := db.Where("id = ? AND store_id = ?", id, store).First(&s).Error; err != nil {
		return out, err
	}
	var items []models.SaleItem
	if err := db.Where("sale_id = ?", s.ID).Order("name, id").Find(&items).Error; err != nil {
		return out, err
	}
	ids := make([]string, len(items))
	for i, it := range items {
		ids[i] = it.ID
	}
	done, err := h.returnedBy(db, store, ids)
	if err != nil {
		return out, err
	}
	method, err := h.payMethod(db, s.ID)
	if err != nil {
		return out, err
	}
	var cashier string
	_ = db.Model(&models.User{}).Select("name").Where("id = ?", s.CashierID).Scan(&cashier).Error
	rets, err := h.summaries(db, store, "AND r.sale_id = ?", maxReturnList, s.ID)
	if err != nil {
		return out, err
	}
	net := netAmounts(items, s.Discount)
	out = saleDetail{ID: s.ID, ReceiptNo: s.ReceiptNo, SoldAt: s.SoldAt, Subtotal: s.Subtotal, Discount: s.Discount, Total: s.Total,
		CashierName: cashier, Method: method, Returns: rets, Items: make([]saleItemOut, len(items))}
	for i, it := range items {
		out.Items[i] = saleItemOut{it.ID, it.ProductID, it.Barcode, it.Name, it.Qty, it.UnitPrice, it.LineTotal, net[it.ID], done[it.ID], it.Qty - done[it.ID]}
	}
	return out, nil
}

func (h *Returns) SalesList(w http.ResponseWriter, r *http.Request) {
	store := storeID(r)
	limit := 30
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > maxSalesList {
			httpx.Error(w, http.StatusBadRequest, fmt.Sprintf("Batas daftar harus 1 sampai %d.", maxSalesList))
			return
		}
		limit = n
	}
	cond, args := "", []any{store}
	if q := strings.TrimSpace(r.URL.Query().Get("q")); q != "" {
		cond = "AND LOWER(s.receipt_no) LIKE ? ESCAPE '\\'"
		args = append(args, "%"+escapeLike(strings.ToLower(q))+"%")
	}
	args = append(args, limit)
	rows := []saleRow{}
	err := h.DB.Raw(`SELECT s.id AS id, s.receipt_no AS receipt_no, s.sold_at AS sold_at, s.total AS total, COALESCE(u.name, '') AS cashier_name,
			COALESCE((SELECT p.method FROM payments p WHERE p.sale_id = s.id ORDER BY p.amount DESC, p.id LIMIT 1), 'cash') AS method,
			COALESCE((SELECT SUM(r.total) FROM sale_returns r WHERE r.sale_id = s.id AND r.store_id = s.store_id), 0) AS returned_total,
			(SELECT COALESCE(SUM(si.qty), 0) FROM sale_items si WHERE si.sale_id = s.id) AS qty,
			(SELECT COALESCE(SUM(ri.qty), 0) FROM sale_return_items ri JOIN sale_items si ON si.id = ri.sale_item_id WHERE si.sale_id = s.id AND ri.store_id = s.store_id) AS returned_qty
		FROM sales s LEFT JOIN users u ON u.id = s.cashier_id
		WHERE s.store_id = ? AND s.status = 'completed' `+cond+` ORDER BY s.sold_at DESC, s.id LIMIT ?`, args...).Scan(&rows).Error
	if err != nil {
		h.fail(w, err)
		return
	}
	for i := range rows {
		rows[i].FullyReturned = rows[i].Qty > 0 && rows[i].ReturnedQty >= rows[i].Qty
	}
	httpx.JSON(w, http.StatusOK, rows)
}

func (h *Returns) SaleGet(w http.ResponseWriter, r *http.Request) {
	d, err := h.saleDetail(h.DB, storeID(r), r.PathValue("id"))
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, d)
}

func (h *Returns) List(w http.ResponseWriter, r *http.Request) {
	store := storeID(r)
	cond, args := "", []any{}
	q := r.URL.Query()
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
		cond += " AND r.created_at >= ? AND r.created_at < ?"
		args = append(args, start, end)
	}
	if s := strings.TrimSpace(q.Get("q")); s != "" {
		like := "%" + escapeLike(strings.ToLower(s)) + "%"
		cond += " AND (LOWER(r.number) LIKE ? ESCAPE '\\' OR LOWER(r.receipt_no) LIKE ? ESCAPE '\\')"
		args = append(args, like, like)
	}
	list, err := h.summaries(h.DB, store, cond, maxReturnList, args...)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}

func (h *Returns) Get(w http.ResponseWriter, r *http.Request) {
	d, err := h.returnDetail(h.DB, storeID(r), r.PathValue("id"))
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, d)
}

func (h *Returns) OpenShifts(w http.ResponseWriter, r *http.Request) {
	out := []struct {
		ID          string    `json:"id"`
		CashierName string    `json:"cashier_name"`
		DeviceID    string    `json:"device_id"`
		OpenedAt    time.Time `json:"opened_at"`
	}{}
	err := h.DB.Raw(`SELECT sh.id AS id, COALESCE(u.name, '') AS cashier_name, sh.device_id AS device_id, sh.opened_at AS opened_at
		FROM shifts sh LEFT JOIN users u ON u.id = sh.cashier_id
		WHERE sh.store_id = ? AND sh.closed_at IS NULL ORDER BY sh.opened_at DESC LIMIT 50`, storeID(r)).Scan(&out).Error
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

// ---- pembuatan ----

type returnLineInput struct {
	SaleItemID string `json:"sale_item_id"`
	Qty        int    `json:"qty"`
	Restock    *bool  `json:"restock"`
}

type returnInput struct {
	ID      string            `json:"id"`
	Lines   []returnLineInput `json:"lines"`
	Reason  string            `json:"reason"`
	ShiftID *string           `json:"shift_id"`
}

func nextReturnNumber(tx *gorm.DB, store uint) (string, error) {
	loc, err := time.LoadLocation(reportTZ)
	if err != nil {
		return "", err
	}
	prefix := "RT-" + time.Now().In(loc).Format("20060102") + "-"
	var n int64
	if err := tx.Model(&models.SaleReturn{}).Where("store_id = ? AND number LIKE ?", store, prefix+"%").Count(&n).Error; err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%04d", prefix, n+1), nil
}

func (h *Returns) Create(w http.ResponseWriter, r *http.Request) {
	var in returnInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.ID = strings.ToLower(strings.TrimSpace(in.ID))
	in.Reason = strings.TrimSpace(in.Reason)
	bad := func(msg string) { httpx.Error(w, http.StatusUnprocessableEntity, msg) }
	switch {
	case !validUUID(in.ID):
		bad("ID retur tidak valid. Muat ulang halaman lalu coba lagi.")
		return
	case len(in.Lines) == 0 || len(in.Lines) > maxReturnLines:
		bad("Pilih minimal satu barang yang dikembalikan.")
		return
	case len([]rune(in.Reason)) > maxNoteLen:
		bad(fmt.Sprintf("Alasan maksimal %d karakter.", maxNoteLen))
		return
	case in.ShiftID != nil && !validUUID(*in.ShiftID):
		bad("Shift tidak valid.")
		return
	}
	seen := map[string]bool{}
	for i, l := range in.Lines {
		if !validUUID(l.SaleItemID) || seen[l.SaleItemID] || l.Qty < 1 || l.Qty > maxQty || l.Restock == nil {
			bad(fmt.Sprintf("Baris %d tidak valid. Jumlah retur harus bilangan bulat minimal 1, barang tidak boleh kembar, dan status masuk stok wajib diisi.", i+1))
			return
		}
		seen[l.SaleItemID] = true
	}

	store, saleID := storeID(r), r.PathValue("id")
	claims, _ := middleware.FromContext(r.Context())
	created := false
	var err error
	for attempt := 0; attempt < 5; attempt++ {
		created = false
		err = h.DB.Transaction(func(tx *gorm.DB) error {
			created, err = h.create(tx, store, saleID, claims.Subject, in)
			return err
		})
		if !errors.Is(err, gorm.ErrDuplicatedKey) { // nomor bentrok dengan permintaan serentak: ulangi
			break
		}
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		err = poErr{http.StatusConflict, "ID retur sudah dipakai. Muat ulang halaman lalu coba lagi."}
	}
	if err != nil {
		h.fail(w, err)
		return
	}
	d, err := h.returnDetail(h.DB, store, in.ID)
	if err != nil {
		h.fail(w, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
		var ret models.SaleReturn
		if h.DB.Where("id = ? AND store_id = ?", in.ID, store).First(&ret).Error == nil {
			audit.Record(h.DB, r, audit.Entry{Action: audit.ReturnCreate, EntityType: "sale_return", EntityID: ret.ID,
				Summary: fmt.Sprintf("Retur %s untuk struk %s: %s, %d baris barang, dikembalikan lewat %s.", ret.Number, ret.ReceiptNo, audit.Rp(ret.Total), len(in.Lines), ret.Method)})
		}
	}
	httpx.JSON(w, status, d)
}

// create menjalankan retur di dalam transaksi. created=false bila id sudah ada (kirim ulang yang sama).
func (h *Returns) create(tx *gorm.DB, store uint, saleID, userID string, in returnInput) (bool, error) {
	if !validUUID(saleID) {
		return false, gorm.ErrRecordNotFound
	}
	var sale models.Sale
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND store_id = ?", saleID, store).First(&sale).Error; err != nil {
		return false, err
	}
	// Idempotensi: dicek setelah baris struk terkunci agar dua kiriman serentak yang sama tidak sama-sama lolos.
	var existing models.SaleReturn
	switch err := tx.Where("id = ?", in.ID).First(&existing).Error; {
	case err == nil:
		if existing.StoreID == store && existing.SaleID == sale.ID {
			return false, nil
		}
		return false, poErr{http.StatusConflict, "ID retur sudah dipakai. Muat ulang halaman lalu coba lagi."}
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return false, err
	}
	if sale.Status != models.SaleCompleted {
		return false, poErr{http.StatusConflict, "Struk ini tidak bisa diretur karena statusnya bukan selesai."}
	}

	var items []models.SaleItem
	if err := tx.Where("sale_id = ?", sale.ID).Find(&items).Error; err != nil {
		return false, err
	}
	byID := make(map[string]models.SaleItem, len(items))
	ids := make([]string, len(items))
	for i, it := range items {
		byID[it.ID], ids[i] = it, it.ID
	}
	done, err := h.returnedBy(tx, store, ids)
	if err != nil {
		return false, err
	}
	net := netAmounts(items, sale.Discount)

	method, err := h.payMethod(tx, sale.ID)
	if err != nil {
		return false, err
	}
	var shiftID *string
	if method == models.PayCash && in.ShiftID != nil {
		var n int64
		if err := tx.Model(&models.Shift{}).Where("id = ? AND store_id = ? AND closed_at IS NULL", *in.ShiftID, store).Count(&n).Error; err != nil {
			return false, err
		}
		if n == 0 {
			return false, poErr{http.StatusUnprocessableEntity, "Shift yang dipilih tidak ditemukan atau sudah ditutup. Pilih shift lain."}
		}
		shiftID = in.ShiftID
	}

	number, err := nextReturnNumber(tx, store)
	if err != nil {
		return false, err
	}
	ret := models.SaleReturn{ID: in.ID, StoreID: store, Number: number, SaleID: sale.ID, ReceiptNo: sale.ReceiptNo,
		Method: method, Reason: in.Reason, ShiftID: shiftID, CreatedBy: userID}
	rows := make([]models.SaleReturnItem, 0, len(in.Lines))
	for _, l := range in.Lines {
		it, ok := byID[l.SaleItemID]
		if !ok {
			return false, poErr{http.StatusUnprocessableEntity, "Ada barang yang tidak termasuk struk ini. Muat ulang halaman lalu coba lagi."}
		}
		if left := it.Qty - done[it.ID]; l.Qty > left {
			return false, poErr{http.StatusUnprocessableEntity, fmt.Sprintf("Jumlah retur melebihi sisa: %s, sisa %d.", it.Name, left)}
		}
		amount := refundFor(net[it.ID], it.Qty, done[it.ID], l.Qty)
		ret.Total += amount
		rows = append(rows, models.SaleReturnItem{ReturnID: ret.ID, StoreID: store, SaleItemID: it.ID, ProductID: it.ProductID,
			Barcode: it.Barcode, Name: it.Name, Qty: l.Qty, UnitPrice: it.UnitPrice, CostPrice: it.CostPrice, Amount: amount, Restock: *l.Restock})
	}
	if err := tx.Create(&ret).Error; err != nil {
		return false, err
	}
	if err := tx.Create(&rows).Error; err != nil {
		return false, err
	}
	for _, row := range rows {
		if !row.Restock {
			continue
		}
		// Unscoped: produk yang dihapus setelah terjual tetap menerima stok kembali.
		res := tx.Unscoped().Model(&models.Product{}).Where("id = ? AND store_id = ?", row.ProductID, store).
			Update("stock", gorm.Expr("stock + ?", row.Qty))
		if res.Error != nil {
			return false, res.Error
		}
		if res.RowsAffected == 0 {
			return false, poErr{http.StatusUnprocessableEntity, fmt.Sprintf("Produk %s tidak ditemukan lagi. Tandai sebagai rusak lalu coba lagi.", row.Name)}
		}
		ref := ret.ID
		if err := tx.Create(&models.StockMovement{StoreID: store, ProductID: row.ProductID, QtyChange: row.Qty,
			Reason: models.ReasonReturn, RefID: &ref, Note: ret.Number}).Error; err != nil {
			return false, err
		}
	}
	return true, nil
}
