package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"kasirgesit/internal/audit"
	"kasirgesit/internal/httpx"
	"kasirgesit/internal/models"
)

// Kontrak: backend/doc/api.md (POST /api/products/{id}/restock).

const maxRestockQty = 1_000_000

type restockInput struct {
	Qty       int    `json:"qty"`
	CostPrice *int64 `json:"cost_price"`
	Note      string `json:"note"`
}

func (p *Product) Restock(w http.ResponseWriter, r *http.Request) {
	var in restockInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	switch {
	case in.Qty < 1 || in.Qty > maxRestockQty:
		httpx.Error(w, http.StatusUnprocessableEntity, fmt.Sprintf("Jumlah masuk harus bilangan bulat 1 sampai %d.", maxRestockQty))
		return
	case in.CostPrice != nil && !moneyOK(*in.CostPrice):
		httpx.Error(w, http.StatusUnprocessableEntity, "Harga beli tidak valid.")
		return
	case len([]rune(in.Note)) > maxNoteLen:
		httpx.Error(w, http.StatusUnprocessableEntity, fmt.Sprintf("Catatan maksimal %d karakter.", maxNoteLen))
		return
	}

	store, id := storeID(r), r.PathValue("id")
	var out models.Product
	err := p.DB.Transaction(func(tx *gorm.DB) error {
		// Atomik di database: stok dan updated_at diubah dalam satu UPDATE.
		set := map[string]any{"stock": gorm.Expr("stock + ?", in.Qty)}
		if in.CostPrice != nil {
			set["cost_price"] = *in.CostPrice
		}
		res := tx.Model(&models.Product{}).Where("id = ? AND store_id = ?", id, store).Updates(set)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Create(&models.StockMovement{
			StoreID: store, ProductID: id, QtyChange: in.Qty, Reason: models.ReasonRestock, Note: in.Note,
		}).Error; err != nil {
			return err
		}
		return tx.Where("id = ? AND store_id = ?", id, store).First(&out).Error
	})
	switch {
	case err == nil:
		sum := fmt.Sprintf("Barang masuk %s: +%d (stok %d menjadi %d)", out.Name, in.Qty, out.Stock-in.Qty, out.Stock)
		if in.CostPrice != nil {
			sum += ", harga beli " + audit.Rp(*in.CostPrice)
		}
		audit.Record(p.DB, r, audit.Entry{Action: audit.ProductRestock, EntityType: "product", EntityID: id, Summary: sum + "."})
		httpx.JSON(w, http.StatusOK, out)
	case errors.Is(err, gorm.ErrRecordNotFound):
		httpx.Error(w, http.StatusNotFound, "Produk tidak ditemukan. Mungkin sudah dihapus. Muat ulang halaman.")
	default:
		log.Errorf("restock: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Gagal menyimpan barang masuk. Coba lagi.")
	}
}
