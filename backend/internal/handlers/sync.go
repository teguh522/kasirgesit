package handlers

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"kasirgesit/internal/httpx"
	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
)

// Kontrak lengkap: backend/doc/api.md (POST /api/sync/transactions).

const (
	maxSalesPerRequest = 100
	maxItemsPerSale    = 200
	maxQty             = 9999
	maxMoney           = int64(1_000_000_000_000)

	statusCreated   = "created"
	statusDuplicate = "duplicate"
	statusRejected  = "rejected"
	statusError     = "error" // gangguan sementara: klien mencoba lagi
)

type Sync struct {
	DB *gorm.DB
}

type syncRequest struct {
	DeviceID string      `json:"device_id"`
	Sales    []saleInput `json:"sales"`
}

type saleInput struct {
	ID        string         `json:"id"`
	ReceiptNo string         `json:"receipt_no"`
	CashierID string         `json:"cashier_id"`
	ShiftID   *string        `json:"shift_id"`
	SoldAt    string         `json:"sold_at"`
	Subtotal  int64          `json:"subtotal"`
	Discount  int64          `json:"discount"`
	Total     int64          `json:"total"`
	Paid      int64          `json:"paid"`
	Change    int64          `json:"change"`
	Items     []itemInput    `json:"items"`
	Payments  []paymentInput `json:"payments"`
}

type itemInput struct {
	ProductID string `json:"product_id"`
	Barcode   string `json:"barcode"`
	Name      string `json:"name"`
	Qty       int    `json:"qty"`
	UnitPrice int64  `json:"unit_price"`
	CostPrice int64  `json:"cost_price"`
	Discount  int64  `json:"discount"`
	LineTotal int64  `json:"line_total"`
}

type paymentInput struct {
	Method string `json:"method"`
	Amount int64  `json:"amount"`
}

type saleResult struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

// rejectError = transaksi tidak valid; tidak ada perubahan data.
type rejectError struct{ msg string }

func (e *rejectError) Error() string { return e.msg }

func reject(format string, a ...any) *rejectError {
	return &rejectError{msg: fmt.Sprintf(format, a...)}
}

var errDuplicate = errors.New("transaksi sudah ada")

func (h *Sync) Transactions(w http.ResponseWriter, r *http.Request) {
	var req syncRequest
	if !httpx.Decode(w, r, &req) {
		return
	}
	req.DeviceID = strings.TrimSpace(req.DeviceID)
	switch {
	case req.DeviceID == "" || len(req.DeviceID) > 16:
		httpx.Error(w, http.StatusBadRequest, "Kode perangkat wajib diisi (maksimal 16 karakter).")
		return
	case len(req.Sales) == 0:
		httpx.Error(w, http.StatusBadRequest, "Tidak ada transaksi yang dikirim.")
		return
	case len(req.Sales) > maxSalesPerRequest:
		httpx.Error(w, http.StatusBadRequest, fmt.Sprintf("Terlalu banyak transaksi dalam satu kiriman (maksimal %d). Kirim bertahap.", maxSalesPerRequest))
		return
	}

	claims, _ := middleware.FromContext(r.Context())
	cashiers, err := h.cashierSet(claims.StoreID)
	if err != nil {
		log.Printf("sync: gagal memuat kasir: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
		return
	}

	results := make([]saleResult, len(req.Sales))
	for i := range req.Sales {
		results[i] = h.processSale(claims.StoreID, claims.Subject, req.DeviceID, cashiers, req.Sales[i])
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"results": results})
}

func (h *Sync) cashierSet(storeID uint) (map[string]bool, error) {
	var ids []string
	if err := h.DB.Model(&models.User{}).Where("store_id = ?", storeID).Pluck("id", &ids).Error; err != nil {
		return nil, err
	}
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set, nil
}

func (h *Sync) processSale(storeID uint, syncedBy, deviceID string, cashiers map[string]bool, in saleInput) saleResult {
	res := saleResult{ID: in.ID}

	soldAt, msg := validateSale(&in)
	if msg == "" && !cashiers[in.CashierID] {
		msg = "Kasir pada transaksi tidak dikenal di toko ini."
	}
	if msg != "" {
		res.Status, res.Error = statusRejected, msg
		return res
	}
	res.ID = in.ID // sudah dinormalkan (huruf kecil)

	err := h.DB.Transaction(func(tx *gorm.DB) error {
		return saveSale(tx, storeID, syncedBy, deviceID, soldAt, in)
	})

	var rej *rejectError
	switch {
	case err == nil:
		res.Status = statusCreated
	case errors.Is(err, errDuplicate):
		res.Status = statusDuplicate
	case errors.As(err, &rej):
		res.Status, res.Error = statusRejected, rej.msg
	case errors.Is(err, gorm.ErrDuplicatedKey):
		res.Status, res.Error = statusRejected, "Nomor struk sudah dipakai transaksi lain."
	default:
		log.Printf("sync: gagal menyimpan transaksi %s: %v", in.ID, err)
		res.Status, res.Error = statusError, "Gangguan sementara di server. Transaksi akan dikirim ulang."
	}
	return res
}

// saveSale berjalan di dalam satu transaksi database: semua atau tidak sama sekali.
func saveSale(tx *gorm.DB, storeID uint, syncedBy, deviceID string, soldAt time.Time, in saleInput) error {
	// Total per produk (satu produk bisa muncul lebih dari sekali pada payload).
	qtyBy := map[string]int{}
	var order []string
	for _, it := range in.Items {
		if _, seen := qtyBy[it.ProductID]; !seen {
			order = append(order, it.ProductID)
		}
		qtyBy[it.ProductID] += it.Qty
	}

	// Produk harus milik toko ini. Yang sudah dihapus tetap dikenali (penjualan sudah terjadi).
	var found []string
	if err := tx.Unscoped().Model(&models.Product{}).
		Where("store_id = ? AND id IN ?", storeID, order).Pluck("id", &found).Error; err != nil {
		return err
	}
	if len(found) != len(order) {
		return reject("Ada produk pada transaksi yang tidak dikenal di toko ini.")
	}

	// Shift harus sudah dikirim lebih dulu dan milik toko ini.
	if in.ShiftID != nil {
		var n int64
		if err := tx.Model(&models.Shift{}).Where("id = ? AND store_id = ?", *in.ShiftID, storeID).Count(&n).Error; err != nil {
			return err
		}
		if n == 0 {
			return reject("Shift tidak dikenal. Kirim shift lebih dulu.")
		}
	}

	sale := models.Sale{
		ID: in.ID, StoreID: storeID, ReceiptNo: in.ReceiptNo, DeviceID: deviceID,
		CashierID: in.CashierID, SyncedBy: syncedBy, ShiftID: in.ShiftID,
		Subtotal: in.Subtotal, Discount: in.Discount, Total: in.Total, Paid: in.Paid, Change: in.Change,
		Status: models.SaleCompleted, SoldAt: soldAt,
	}
	// Idempotensi: id yang sudah ada diabaikan. Pelanggaran unik lain (nomor struk) tetap menjadi error.
	ins := tx.Omit(clause.Associations).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoNothing: true}).
		Create(&sale)
	if ins.Error != nil {
		return ins.Error
	}
	if ins.RowsAffected == 0 {
		var n int64
		if err := tx.Model(&models.Sale{}).Where("id = ? AND store_id = ?", in.ID, storeID).Count(&n).Error; err != nil {
			return err
		}
		if n == 0 {
			return reject("ID transaksi sudah dipakai di toko lain.")
		}
		return errDuplicate
	}

	items := make([]models.SaleItem, len(in.Items))
	for i, it := range in.Items {
		items[i] = models.SaleItem{
			ID: uuid.NewString(), SaleID: in.ID, StoreID: storeID, ProductID: it.ProductID,
			Barcode: it.Barcode, Name: it.Name, Qty: it.Qty, UnitPrice: it.UnitPrice,
			CostPrice: it.CostPrice, Discount: it.Discount, LineTotal: it.LineTotal,
		}
	}
	if err := tx.CreateInBatches(&items, 100).Error; err != nil {
		return err
	}
	pays := make([]models.Payment, len(in.Payments))
	for i, p := range in.Payments {
		pays[i] = models.Payment{ID: uuid.NewString(), SaleID: in.ID, StoreID: storeID, Method: p.Method, Amount: p.Amount}
	}
	if err := tx.Create(&pays).Error; err != nil {
		return err
	}

	// Kurangi stok secara atomik (boleh minus) dan perbarui updated_at agar pull sinkron membawanya.
	now := time.Now()
	for _, pid := range order {
		q := qtyBy[pid]
		if err := tx.Unscoped().Model(&models.Product{}).
			Where("id = ? AND store_id = ?", pid, storeID).
			UpdateColumns(map[string]any{"stock": gorm.Expr("stock - ?", q), "updated_at": now}).Error; err != nil {
			return err
		}
		ref := in.ID
		if err := tx.Create(&models.StockMovement{
			StoreID: storeID, ProductID: pid, QtyChange: -q, Reason: models.ReasonSale, RefID: &ref,
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

// validateSale memeriksa transaksi tanpa menyentuh database (aturan di api.md).
// Mengembalikan waktu transaksi dan pesan galat ("" = valid). ID dinormalkan ke huruf kecil.
func validateSale(in *saleInput) (time.Time, string) {
	id, err := uuid.Parse(in.ID)
	if err != nil {
		return time.Time{}, "ID transaksi tidak valid."
	}
	in.ID = id.String()

	in.ReceiptNo = strings.TrimSpace(in.ReceiptNo)
	if in.ReceiptNo == "" || len(in.ReceiptNo) > 40 {
		return time.Time{}, "Nomor struk wajib diisi (maksimal 40 karakter)."
	}
	soldAt, err := time.Parse(time.RFC3339, in.SoldAt)
	if err != nil {
		return time.Time{}, "Waktu transaksi tidak valid."
	}
	cid, err := uuid.Parse(in.CashierID)
	if err != nil {
		return time.Time{}, "ID kasir tidak valid."
	}
	in.CashierID = cid.String()
	if in.ShiftID != nil {
		sid, err := uuid.Parse(*in.ShiftID)
		if err != nil {
			return time.Time{}, "ID shift tidak valid."
		}
		norm := sid.String()
		in.ShiftID = &norm
	}

	if n := len(in.Items); n < 1 || n > maxItemsPerSale {
		return time.Time{}, fmt.Sprintf("Transaksi harus berisi 1 sampai %d item.", maxItemsPerSale)
	}
	var sum int64
	for i := range in.Items {
		it := &in.Items[i]
		pid, err := uuid.Parse(it.ProductID)
		if err != nil {
			return time.Time{}, fmt.Sprintf("ID produk pada item %d tidak valid.", i+1)
		}
		it.ProductID = pid.String()
		it.Name = strings.TrimSpace(it.Name)
		switch {
		case it.Name == "" || len(it.Name) > 255:
			return time.Time{}, fmt.Sprintf("Nama produk pada item %d tidak valid.", i+1)
		case it.Qty < 1 || it.Qty > maxQty:
			return time.Time{}, fmt.Sprintf("Jumlah pada item %d harus 1 sampai %d.", i+1, maxQty)
		case !moneyOK(it.UnitPrice) || !moneyOK(it.CostPrice) || !moneyOK(it.Discount) || !moneyOK(it.LineTotal):
			return time.Time{}, fmt.Sprintf("Nilai uang pada item %d tidak valid.", i+1)
		}
		gross := it.UnitPrice * int64(it.Qty) // <= 1e12 * 9999: aman di int64
		if it.Discount > gross {
			return time.Time{}, fmt.Sprintf("Diskon pada item %d melebihi harganya.", i+1)
		}
		if it.LineTotal != gross-it.Discount {
			return time.Time{}, fmt.Sprintf("Total pada item %d tidak cocok dengan harga dikali jumlah.", i+1)
		}
		sum += it.LineTotal
	}

	if !moneyOK(in.Subtotal) || !moneyOK(in.Discount) || !moneyOK(in.Total) || !moneyOK(in.Paid) || !moneyOK(in.Change) {
		return time.Time{}, "Nilai uang transaksi tidak valid."
	}
	if in.Subtotal != sum {
		return time.Time{}, "Subtotal tidak cocok dengan jumlah semua item."
	}
	if in.Discount > in.Subtotal {
		return time.Time{}, "Diskon melebihi subtotal."
	}
	if in.Total != in.Subtotal-in.Discount {
		return time.Time{}, "Total tidak cocok dengan subtotal dikurangi diskon."
	}

	if n := len(in.Payments); n < 1 || n > 3 {
		return time.Time{}, "Transaksi harus punya 1 sampai 3 pembayaran."
	}
	var paySum int64
	hasCash := false
	for i, p := range in.Payments {
		switch p.Method {
		case models.PayCash:
			hasCash = true
		case models.PayQRIS, models.PayTransfer:
		default:
			return time.Time{}, fmt.Sprintf("Metode pembayaran %d tidak dikenal.", i+1)
		}
		if !moneyOK(p.Amount) {
			return time.Time{}, fmt.Sprintf("Nilai pembayaran %d tidak valid.", i+1)
		}
		paySum += p.Amount
	}
	if paySum != in.Total {
		return time.Time{}, "Jumlah pembayaran tidak cocok dengan total."
	}
	if in.Paid < in.Total {
		return time.Time{}, "Uang diterima kurang dari total."
	}
	if in.Change != in.Paid-in.Total {
		return time.Time{}, "Kembalian tidak cocok dengan uang diterima dikurangi total."
	}
	if !hasCash && in.Paid != in.Total {
		return time.Time{}, "Pembayaran non-tunai harus pas dengan total."
	}
	return soldAt, ""
}

func moneyOK(v int64) bool { return v >= 0 && v <= maxMoney }
