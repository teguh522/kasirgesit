package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"sort"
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

// Kontrak lengkap: backend/doc/api.md (bagian Retur ke supplier, tahap 21).

const (
	maxSRItems     = 200
	maxSRQty       = 1_000_000
	maxSRList      = 200
	maxSRReference = 60
)

var srReasons = map[string]bool{"damaged": true, "expired": true, "wrong_item": true, "other": true}
var srResolutions = map[string]bool{models.ResolutionRefund: true, models.ResolutionCredit: true, models.ResolutionReplacement: true}

type SupplierReturns struct {
	DB *gorm.DB
}

type srItemInput struct {
	ProductID string `json:"product_id"`
	Qty       int    `json:"qty"`
	Reason    string `json:"reason"`
}

type srInput struct {
	ID         string        `json:"id"`
	SupplierID string        `json:"supplier_id"`
	Resolution string        `json:"resolution"`
	Reference  string        `json:"reference"`
	Note       string        `json:"note"`
	Items      []srItemInput `json:"items"`
}

type srItemOut struct {
	ID        string `json:"id"`
	ProductID string `json:"product_id"`
	Barcode   string `json:"barcode"`
	Name      string `json:"name"`
	Unit      string `json:"unit"`
	Qty       int    `json:"qty"`
	UnitCost  int64  `json:"unit_cost"`
	LineTotal int64  `json:"line_total"`
	Reason    string `json:"reason"`
}

type srSummary struct {
	ID           string    `json:"id"`
	Number       string    `json:"number"`
	SupplierID   string    `json:"supplier_id"`
	SupplierName string    `json:"supplier_name"`
	Resolution   string    `json:"resolution"`
	Reference    string    `json:"reference"`
	Note         string    `json:"note"`
	Total        int64     `json:"total"`
	ItemCount    int       `json:"item_count"`
	Qty          int       `json:"qty"`
	CreatedBy    string    `json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
}

type srDetail struct {
	srSummary
	Items []srItemOut `json:"items"`
}

func (h *SupplierReturns) fail(w http.ResponseWriter, err error) {
	var pe poErr
	switch {
	case errors.As(err, &pe):
		httpx.Error(w, pe.status, pe.msg)
	case errors.Is(err, gorm.ErrRecordNotFound):
		httpx.Error(w, http.StatusNotFound, "Retur ke supplier tidak ditemukan. Muat ulang halaman lalu coba lagi.")
	default:
		log.Errorf("supplier-returns: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
	}
}

const srSelect = `SELECT r.id, r.number, r.supplier_id, COALESCE(s.name, '') AS supplier_name, r.resolution, r.reference, r.note, r.total,
		COALESCE(u.name, '') AS created_by, r.created_at,
		(SELECT COUNT(*) FROM supplier_return_items i WHERE i.return_id = r.id) AS item_count,
		(SELECT COALESCE(SUM(i.qty), 0) FROM supplier_return_items i WHERE i.return_id = r.id) AS qty
	FROM supplier_returns r
	LEFT JOIN suppliers s ON s.id = r.supplier_id
	LEFT JOIN users u ON u.id = r.created_by
	WHERE r.store_id = ?`

func (h *SupplierReturns) List(w http.ResponseWriter, r *http.Request) {
	store := storeID(r)
	cond, args := "", []any{store}
	q := r.URL.Query()
	if sid := q.Get("supplier_id"); sid != "" {
		if !validUUID(sid) {
			httpx.Error(w, http.StatusUnprocessableEntity, "Supplier tidak valid.")
			return
		}
		cond += " AND r.supplier_id = ?"
		args = append(args, sid)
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
		cond += " AND r.created_at >= ? AND r.created_at < ?"
		args = append(args, start, end)
	}
	if s := strings.TrimSpace(q.Get("q")); s != "" {
		like := "%" + escapeLike(strings.ToLower(s)) + "%"
		cond += " AND (LOWER(r.number) LIKE ? ESCAPE '\\' OR LOWER(r.reference) LIKE ? ESCAPE '\\')"
		args = append(args, like, like)
	}
	out := []srSummary{}
	if err := h.DB.Raw(srSelect+cond+fmt.Sprintf(" ORDER BY r.created_at DESC LIMIT %d", maxSRList), args...).Scan(&out).Error; err != nil {
		h.fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *SupplierReturns) detail(db *gorm.DB, store uint, id string) (srDetail, error) {
	var out srDetail
	if !validUUID(id) {
		return out, gorm.ErrRecordNotFound
	}
	var rows []srSummary
	if err := db.Raw(srSelect+" AND r.id = ?", store, id).Scan(&rows).Error; err != nil {
		return out, err
	}
	if len(rows) == 0 {
		return out, gorm.ErrRecordNotFound
	}
	out.srSummary = rows[0]
	var items []models.SupplierReturnItem
	if err := db.Where("return_id = ?", id).Order("name, id").Find(&items).Error; err != nil {
		return out, err
	}
	out.Items = make([]srItemOut, len(items))
	for i, it := range items {
		out.Items[i] = srItemOut{it.ID, it.ProductID, it.Barcode, it.Name, it.Unit, it.Qty, it.UnitCost, it.LineTotal, it.Reason}
	}
	return out, nil
}

func (h *SupplierReturns) Get(w http.ResponseWriter, r *http.Request) {
	d, err := h.detail(h.DB, storeID(r), r.PathValue("id"))
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, d)
}

func (in *srInput) validate() error {
	bad := func(msg string) error { return poErr{http.StatusUnprocessableEntity, msg} }
	in.Reference, in.Note = strings.TrimSpace(in.Reference), strings.TrimSpace(in.Note)
	switch {
	case !validUUID(in.ID):
		return bad("ID retur tidak valid.")
	case !validUUID(in.SupplierID):
		return bad("Pilih supplier terlebih dulu.")
	case !srResolutions[in.Resolution]:
		return bad("Pilih penyelesaian: uang kembali, potong tagihan, atau tukar barang.")
	case len([]rune(in.Reference)) > maxSRReference:
		return bad(fmt.Sprintf("Nomor referensi maksimal %d karakter.", maxSRReference))
	case len([]rune(in.Note)) > maxNoteLen:
		return bad(fmt.Sprintf("Catatan maksimal %d karakter.", maxNoteLen))
	case len(in.Items) == 0 || len(in.Items) > maxSRItems:
		return bad(fmt.Sprintf("Tambahkan 1 sampai %d barang yang akan diretur.", maxSRItems))
	}
	seen := map[string]bool{}
	for i, it := range in.Items {
		if !validUUID(it.ProductID) || seen[it.ProductID] || it.Qty < 1 || it.Qty > maxSRQty || !srReasons[it.Reason] {
			return bad(fmt.Sprintf("Baris %d tidak valid. Jumlah harus bilangan bulat 1 sampai %d, alasan dipilih, dan barang tidak boleh kembar.", i+1, maxSRQty))
		}
		seen[it.ProductID] = true
	}
	return nil
}

func srNumber(tx *gorm.DB, store uint) (string, error) {
	loc, err := time.LoadLocation(reportTZ)
	if err != nil {
		return "", err
	}
	prefix := "RS-" + time.Now().In(loc).Format("20060102") + "-"
	var n int64
	if err := tx.Model(&models.SupplierReturn{}).Where("store_id = ? AND number LIKE ?", store, prefix+"%").Count(&n).Error; err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%04d", prefix, n+1), nil
}

func (h *SupplierReturns) Create(w http.ResponseWriter, r *http.Request) {
	var in srInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	if err := in.validate(); err != nil {
		h.fail(w, err)
		return
	}
	store := storeID(r)
	claims, _ := middleware.FromContext(r.Context())
	existed := false
	var number string
	var total int64
	var totalQty int
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		// Serialkan pembuatan retur per toko: nomor urut aman dan id kembar serentak tidak ganda.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", int64(21)<<32|int64(store)).Error; err != nil {
			return err
		}
		var prev models.SupplierReturn
		res := tx.Where("id = ?", in.ID).Limit(1).Find(&prev)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected > 0 {
			if prev.StoreID != store {
				return poErr{http.StatusConflict, "ID retur sudah dipakai. Muat ulang halaman lalu coba lagi."}
			}
			existed = true
			return nil
		}
		var sup models.Supplier // soft delete: yang dihapus tidak ditemukan
		if err := tx.Where("id = ? AND store_id = ?", in.SupplierID, store).First(&sup).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return poErr{http.StatusUnprocessableEntity, "Supplier tidak ditemukan atau sudah dihapus. Pilih supplier lain."}
			}
			return err
		}
		ids := make([]string, len(in.Items))
		for i, it := range in.Items {
			ids[i] = it.ProductID
		}
		sort.Strings(ids)
		var prods []models.Product
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("store_id = ? AND id IN ?", store, ids).Order("id").Find(&prods).Error; err != nil {
			return err
		}
		byID := make(map[string]models.Product, len(prods))
		for _, p := range prods {
			byID[p.ID] = p
		}
		var nerr error
		if number, nerr = srNumber(tx, store); nerr != nil {
			return nerr
		}
		ret := models.SupplierReturn{
			ID: in.ID, StoreID: store, Number: number, SupplierID: sup.ID, Resolution: in.Resolution,
			Reference: in.Reference, Note: in.Note, CreatedBy: claims.Subject,
		}
		items := make([]models.SupplierReturnItem, 0, len(in.Items))
		for _, line := range in.Items {
			p, ok := byID[line.ProductID]
			if !ok {
				return poErr{http.StatusUnprocessableEntity, "Ada barang yang tidak ditemukan atau sudah dihapus. Muat ulang halaman lalu coba lagi."}
			}
			if line.Qty > p.Stock {
				return poErr{http.StatusUnprocessableEntity, fmt.Sprintf("Stok %s hanya %d, tidak bisa diretur %d.", p.Name, p.Stock, line.Qty)}
			}
			lt := int64(line.Qty) * p.CostPrice
			total += lt
			totalQty += line.Qty
			items = append(items, models.SupplierReturnItem{
				ReturnID: in.ID, ProductID: p.ID, Barcode: p.Barcode, Name: p.Name, Unit: p.Unit,
				Qty: line.Qty, UnitCost: p.CostPrice, LineTotal: lt, Reason: line.Reason,
			})
		}
		ret.Total = total
		if err := tx.Create(&ret).Error; err != nil {
			return err
		}
		if err := tx.Create(&items).Error; err != nil {
			return err
		}
		ref := ret.ID
		for _, it := range items {
			if err := tx.Model(&models.Product{}).Where("id = ? AND store_id = ?", it.ProductID, store).
				Updates(map[string]any{"stock": gorm.Expr("stock - ?", it.Qty), "updated_at": time.Now()}).Error; err != nil {
				return err
			}
			if err := tx.Create(&models.StockMovement{
				StoreID: store, ProductID: it.ProductID, QtyChange: -it.Qty, Reason: models.ReasonSupplierReturn,
				RefID: &ref, Note: "Retur " + number + " ke " + sup.Name,
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		h.fail(w, err)
		return
	}
	status := http.StatusCreated
	if existed {
		status = http.StatusOK
	} else {
		audit.Record(h.DB, r, audit.Entry{Action: audit.SupplierReturnCreate, EntityType: "supplier_return", EntityID: in.ID,
			Summary: fmt.Sprintf("Retur %s ke supplier: %d pcs dari %d baris, nilai %s.", number, totalQty, len(in.Items), audit.Rp(total))})
	}
	d, err := h.detail(h.DB, store, in.ID)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.JSON(w, status, d)
}
