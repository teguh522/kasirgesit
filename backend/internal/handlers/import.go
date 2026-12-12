package handlers

import (
	"fmt"
	"net/http"
	"strings"

	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"kasirgesit/internal/audit"
	"kasirgesit/internal/httpx"
	"kasirgesit/internal/models"
)

// Kontrak: backend/doc/api.md (POST /api/products/import).

const (
	maxImportRows   = 1000
	maxImportErrors = 50
	maxStockValue   = 1_000_000
)

type importRequest struct {
	Rows []productInput `json:"rows"`
}

type importRowError struct {
	Row   int    `json:"row"`
	Error string `json:"error"`
}

// validateImportRow memakai aturan produk biasa ditambah batas panjang dan nilai.
func validateImportRow(in *productInput) string {
	if msg := in.normalize(); msg != "" {
		return msg
	}
	switch {
	case len(in.Barcode) > 64:
		return "Barcode maksimal 64 karakter."
	case len([]rune(in.Name)) > 200:
		return "Nama produk maksimal 200 karakter."
	case len([]rune(in.Category)) > 100 || len([]rune(in.Unit)) > 20:
		return "Kategori maksimal 100 karakter dan satuan maksimal 20 karakter."
	case !moneyOK(in.CostPrice) || !moneyOK(in.SellPrice):
		return "Harga tidak valid."
	case in.Stock < 0:
		return "Stok tidak boleh minus."
	case in.Stock > maxStockValue || in.MinStock > maxStockValue:
		return fmt.Sprintf("Stok terlalu besar (maksimal %d).", maxStockValue)
	}
	return ""
}

func (p *Product) Import(w http.ResponseWriter, r *http.Request) {
	var req importRequest
	if !httpx.Decode(w, r, &req) {
		return
	}
	switch {
	case len(req.Rows) == 0:
		httpx.Error(w, http.StatusBadRequest, "Tidak ada baris untuk diimpor. Periksa isi berkas CSV.")
		return
	case len(req.Rows) > maxImportRows:
		httpx.Error(w, http.StatusBadRequest, fmt.Sprintf("Terlalu banyak baris (maksimal %d). Bagi berkas menjadi beberapa bagian.", maxImportRows))
		return
	}

	var errs []importRowError
	total := 0
	seen := map[string]int{}
	for i := range req.Rows {
		msg := validateImportRow(&req.Rows[i])
		if msg == "" {
			if first, dup := seen[req.Rows[i].Barcode]; dup {
				msg = fmt.Sprintf("Barcode sama dengan baris %d.", first)
			} else {
				seen[req.Rows[i].Barcode] = i + 1
			}
		}
		if msg != "" {
			total++
			if len(errs) < maxImportErrors {
				errs = append(errs, importRowError{Row: i + 1, Error: msg})
			}
		}
	}
	if total > 0 {
		httpx.JSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error": fmt.Sprintf("Ada %d baris yang perlu diperbaiki. Tidak ada produk yang diimpor.", total),
			"rows":  errs,
		})
		return
	}

	store := storeID(r)
	created, updated := 0, 0
	err := p.DB.Transaction(func(tx *gorm.DB) error {
		barcodes := make([]string, 0, len(req.Rows))
		for _, row := range req.Rows {
			barcodes = append(barcodes, row.Barcode)
		}
		var existing []models.Product
		if err := tx.Where("store_id = ? AND barcode IN ?", store, barcodes).Find(&existing).Error; err != nil {
			return err
		}
		byBarcode := make(map[string]models.Product, len(existing))
		for _, e := range existing {
			byBarcode[e.Barcode] = e
		}
		cats := map[string]string{} // huruf kecil -> ejaan yang dipakai (DB dulu, lalu ejaan pertama di berkas)
		for i := range req.Rows {
			c := req.Rows[i].Category
			if c == "" {
				continue
			}
			k := strings.ToLower(c)
			if _, ok := cats[k]; !ok {
				canon, err := canonicalCategory(tx, store, c)
				if err != nil {
					return err
				}
				cats[k] = canon
			}
			req.Rows[i].Category = cats[k]
		}
		for _, row := range req.Rows {
			if e, ok := byBarcode[row.Barcode]; ok {
				// Stok pada berkas diabaikan untuk produk yang sudah ada.
				if err := tx.Model(&models.Product{}).Where("id = ? AND store_id = ?", e.ID, store).Updates(map[string]any{
					"name": row.Name, "category": row.Category, "unit": row.Unit,
					"cost_price": row.CostPrice, "sell_price": row.SellPrice, "min_stock": row.MinStock,
				}).Error; err != nil {
					return err
				}
				updated++
				continue
			}
			prod := models.Product{
				StoreID: store, Barcode: row.Barcode, Name: row.Name, Category: row.Category, Unit: row.Unit,
				CostPrice: row.CostPrice, SellPrice: row.SellPrice, Stock: row.Stock, MinStock: row.MinStock, Active: true,
			}
			if err := tx.Create(&prod).Error; err != nil {
				return err
			}
			created++
		}
		return nil
	})
	if err != nil {
		log.Errorf("import produk: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Gagal mengimpor produk. Tidak ada yang tersimpan. Coba lagi.")
		return
	}
	audit.Record(p.DB, r, audit.Entry{Action: audit.ProductImport, EntityType: "product",
		Summary: fmt.Sprintf("Impor produk dari CSV: %d produk baru, %d produk diperbarui.", created, updated)})
	httpx.JSON(w, http.StatusOK, map[string]int{"created": created, "updated": updated})
}
