package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"strconv"
	"time"

	"gorm.io/gorm"

	"kasirgesit/internal/audit"
	"kasirgesit/internal/httpx"
	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
)

type Product struct {
	DB *gorm.DB
}

type productInput struct {
	Barcode   string `json:"barcode"`
	Name      string `json:"name"`
	Category  string `json:"category"`
	Unit      string `json:"unit"`
	CostPrice int64  `json:"cost_price"`
	SellPrice int64  `json:"sell_price"`
	Stock     int    `json:"stock"`
	MinStock  int    `json:"min_stock"`
	Active    *bool  `json:"active"`
}

func (in *productInput) normalize() string {
	in.Barcode = strings.TrimSpace(in.Barcode)
	in.Name = strings.TrimSpace(in.Name)
	in.Category = cleanCategory(in.Category)
	in.Unit = strings.TrimSpace(in.Unit)
	if in.Unit == "" {
		in.Unit = "pcs"
	}
	switch {
	case in.Barcode == "":
		return "Barcode wajib diisi. Pindai barcode atau ketik kodenya."
	case in.Name == "":
		return "Nama produk wajib diisi."
	case in.SellPrice < 0 || in.CostPrice < 0:
		return "Harga tidak boleh minus."
	case in.MinStock < 0:
		return "Stok minimum tidak boleh minus."
	}
	return ""
}

// cleanCategory membuang spasi di tepi dan mengganti spasi ganda dengan satu.
func cleanCategory(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// canonicalCategory mengembalikan ejaan kategori yang sudah dipakai produk lain di toko (tak peka huruf
// besar/kecil, paling banyak dipakai menang); bila belum ada, nama apa adanya. Lihat api.md, tahap 14.
func canonicalCategory(tx *gorm.DB, store uint, name string) (string, error) {
	if name == "" {
		return "", nil
	}
	var found []string
	err := tx.Model(&models.Product{}).
		Where("store_id = ? AND lower(category) = lower(?)", store, name).
		Group("category").Order("count(*) DESC, category ASC").Limit(1).
		Pluck("category", &found).Error
	if err != nil || len(found) == 0 {
		return name, err
	}
	return found[0], nil
}

func storeID(r *http.Request) uint {
	c, _ := middleware.FromContext(r.Context())
	return c.StoreID
}

func tenantID(r *http.Request) uint {
	c, _ := middleware.FromContext(r.Context())
	return c.TenantID
}

// List: GET /api/products?q=&category=&since=<RFC3339>
// Dengan since, produk yang dihapus ikut dikirim (deleted_at terisi) agar klien offline bisa menghapusnya.
func (p *Product) List(w http.ResponseWriter, r *http.Request) {
	q := p.DB.Where("store_id = ?", storeID(r))

	if s := r.URL.Query().Get("since"); s != "" {
		t, err := time.Parse(time.RFC3339Nano, s)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "Format waktu 'since' tidak valid. Gunakan format RFC3339.")
			return
		}
		q = q.Unscoped().Where("updated_at > ?", t)
	}
	if s := strings.TrimSpace(r.URL.Query().Get("q")); s != "" {
		like := "%" + escapeLike(strings.ToLower(s)) + "%"
		q = q.Where("(LOWER(name) LIKE ? ESCAPE '\\' OR barcode LIKE ? ESCAPE '\\')", like, like)
	}
	if c := r.URL.Query().Get("category"); c != "" {
		q = q.Where("category = ?", c)
	}

	products := []models.Product{}
	if err := q.Order("updated_at ASC, name ASC").Limit(5000).Find(&products).Error; err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal memuat produk. Coba lagi.")
		return
	}
	httpx.JSON(w, http.StatusOK, products)
}

func (p *Product) Get(w http.ResponseWriter, r *http.Request) {
	var prod models.Product
	if err := p.DB.Where("id = ? AND store_id = ?", r.PathValue("id"), storeID(r)).First(&prod).Error; err != nil {
		notFoundOrFail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, prod)
}

func (p *Product) Create(w http.ResponseWriter, r *http.Request) {
	var in productInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.normalize(); msg != "" {
		httpx.Error(w, http.StatusUnprocessableEntity, msg)
		return
	}
	cat, err := canonicalCategory(p.DB, storeID(r), in.Category)
	if err != nil {
		saveFailed(w, err)
		return
	}
	prod := models.Product{
		StoreID: storeID(r), Barcode: in.Barcode, Name: in.Name, Category: cat, Unit: in.Unit,
		CostPrice: in.CostPrice, SellPrice: in.SellPrice, Stock: in.Stock, MinStock: in.MinStock, Active: true,
	}
	if in.Active != nil {
		prod.Active = *in.Active
	}
	if err := p.DB.Create(&prod).Error; err != nil {
		saveFailed(w, err)
		return
	}
	audit.Record(p.DB, r, audit.Entry{Action: audit.ProductCreate, EntityType: "product", EntityID: prod.ID,
		Summary: fmt.Sprintf("Menambah produk %s (barcode %s): harga jual %s, harga beli %s, stok %d.", prod.Name, prod.Barcode, audit.Rp(prod.SellPrice), audit.Rp(prod.CostPrice), prod.Stock)})
	httpx.JSON(w, http.StatusCreated, prod)
}

func (p *Product) Update(w http.ResponseWriter, r *http.Request) {
	var in productInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.normalize(); msg != "" {
		httpx.Error(w, http.StatusUnprocessableEntity, msg)
		return
	}
	var prod models.Product
	if err := p.DB.Where("id = ? AND store_id = ?", r.PathValue("id"), storeID(r)).First(&prod).Error; err != nil {
		notFoundOrFail(w, err)
		return
	}
	cat, err := canonicalCategory(p.DB, storeID(r), in.Category)
	if err != nil {
		saveFailed(w, err)
		return
	}
	before := prod
	prod.Barcode, prod.Name, prod.Category, prod.Unit = in.Barcode, in.Name, cat, in.Unit
	prod.CostPrice, prod.SellPrice, prod.Stock, prod.MinStock = in.CostPrice, in.SellPrice, in.Stock, in.MinStock
	if in.Active != nil {
		prod.Active = *in.Active
	}
	if err := p.DB.Save(&prod).Error; err != nil {
		saveFailed(w, err)
		return
	}
	if diff := productDiff(before, prod); diff != "" {
		audit.Record(p.DB, r, audit.Entry{Action: audit.ProductUpdate, EntityType: "product", EntityID: prod.ID,
			Summary: fmt.Sprintf("Mengubah produk %s: %s.", before.Name, diff)})
	}
	httpx.JSON(w, http.StatusOK, prod)
}

// productDiff merangkum field produk yang berubah (kosong bila tidak ada).
func productDiff(a, b models.Product) string {
	yn := func(v bool) string {
		if v {
			return "aktif"
		}
		return "nonaktif"
	}
	return audit.Join(
		audit.Change("nama", a.Name, b.Name),
		audit.Change("barcode", a.Barcode, b.Barcode),
		audit.Change("kategori", orDash(a.Category), orDash(b.Category)),
		audit.Change("satuan", a.Unit, b.Unit),
		audit.Change("harga jual", audit.Rp(a.SellPrice), audit.Rp(b.SellPrice)),
		audit.Change("harga beli", audit.Rp(a.CostPrice), audit.Rp(b.CostPrice)),
		audit.Change("stok", strconv.Itoa(a.Stock), strconv.Itoa(b.Stock)),
		audit.Change("stok minimum", strconv.Itoa(a.MinStock), strconv.Itoa(b.MinStock)),
		audit.Change("status", yn(a.Active), yn(b.Active)),
	)
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// Delete: soft delete, riwayat transaksi tetap aman.
func (p *Product) Delete(w http.ResponseWriter, r *http.Request) {
	var old models.Product
	_ = p.DB.Where("id = ? AND store_id = ?", r.PathValue("id"), storeID(r)).First(&old).Error
	res := p.DB.Where("id = ? AND store_id = ?", r.PathValue("id"), storeID(r)).Delete(&models.Product{})
	if res.Error != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal menghapus produk. Coba lagi.")
		return
	}
	if res.RowsAffected == 0 {
		httpx.Error(w, http.StatusNotFound, "Produk tidak ditemukan. Mungkin sudah dihapus.")
		return
	}
	audit.Record(p.DB, r, audit.Entry{Action: audit.ProductDelete, EntityType: "product", EntityID: old.ID,
		Summary: fmt.Sprintf("Menghapus produk %s (barcode %s, stok %d).", old.Name, old.Barcode, old.Stock)})
	w.WriteHeader(http.StatusNoContent)
}

func notFoundOrFail(w http.ResponseWriter, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		httpx.Error(w, http.StatusNotFound, "Data tidak ditemukan. Muat ulang halaman lalu coba lagi.")
		return
	}
	httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
}

func saveFailed(w http.ResponseWriter, err error) {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		httpx.Error(w, http.StatusConflict, "Data sudah ada (barcode atau nama pengguna kembar). Gunakan yang lain.")
		return
	}
	httpx.Error(w, http.StatusInternalServerError, "Gagal menyimpan. Coba lagi.")
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
