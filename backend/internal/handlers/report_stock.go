package handlers

import (
	"net/http"
	"time"

	log "github.com/sirupsen/logrus"

	"kasirgesit/internal/httpx"
	"kasirgesit/internal/middleware"
)

// Kontrak lengkap: backend/doc/api.md (GET /api/reports/stock).

type stockItem struct {
	ProductID  string `json:"product_id"`
	Barcode    string `json:"barcode"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	Unit       string `json:"unit"`
	Stock      int64  `json:"stock"`
	MinStock   int64  `json:"min_stock"`
	CostPrice  int64  `json:"cost_price"`
	SellPrice  int64  `json:"sell_price"`
	StockValue int64  `json:"stock_value"`
	Status     string `json:"status"`
	SoldQty    int64  `json:"sold_qty"`
	Restock    int64  `json:"restock_qty"`
	Adjustment int64  `json:"adjustment_qty"`
	ReturnQty  int64  `json:"return_qty"`
}

func (h *Report) Stock(w http.ResponseWriter, r *http.Request) {
	loc, err := time.LoadLocation(reportTZ)
	if err != nil {
		log.Errorf("report: zona waktu: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
		return
	}
	fromS, toS, start, end, ok := parseRange(w, r, loc)
	if !ok {
		return
	}
	claims, _ := middleware.FromContext(r.Context())
	store := claims.StoreID

	items := []stockItem{}
	if err := h.DB.Raw(`SELECT p.id AS product_id, p.barcode, p.name, p.category, p.unit, p.stock, p.min_stock, p.cost_price, p.sell_price,
			GREATEST(p.stock, 0) * p.cost_price AS stock_value,
			CASE WHEN p.stock <= 0 THEN 'out' WHEN p.stock <= p.min_stock THEN 'low' ELSE 'ok' END AS status,
			COALESCE(m.sold, 0) AS sold_qty, COALESCE(m.restock, 0) AS restock, COALESCE(m.adjustment, 0) AS adjustment, COALESCE(m.returned, 0) AS return_qty
		FROM products p
		LEFT JOIN (
			SELECT product_id,
				SUM(CASE WHEN reason = 'sale' THEN -qty_change ELSE 0 END) AS sold,
				SUM(CASE WHEN reason = 'restock' THEN qty_change ELSE 0 END) AS restock,
				SUM(CASE WHEN reason = 'adjustment' THEN qty_change ELSE 0 END) AS adjustment,
				SUM(CASE WHEN reason = 'return' THEN qty_change ELSE 0 END) AS returned
			FROM stock_movements WHERE store_id = ? AND created_at >= ? AND created_at < ?
			GROUP BY product_id
		) m ON m.product_id = p.id
		WHERE p.store_id = ? AND p.active = true AND p.deleted_at IS NULL
		ORDER BY CASE WHEN p.stock <= 0 THEN 0 WHEN p.stock <= p.min_stock THEN 1 ELSE 2 END, p.name`, store, start, end, store).Scan(&items).Error; err != nil {
		log.Errorf("report: stok: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
		return
	}

	var sum struct {
		ProductCount int64 `json:"product_count"`
		TotalStock   int64 `json:"total_stock"`
		CostValue    int64 `json:"cost_value"`
		SellValue    int64 `json:"sell_value"`
		OutCount     int64 `json:"out_count"`
		LowCount     int64 `json:"low_count"`
	}
	for _, it := range items {
		sum.ProductCount++
		if it.Stock > 0 {
			sum.TotalStock += it.Stock
			sum.SellValue += it.Stock * it.SellPrice
		}
		sum.CostValue += it.StockValue
		switch it.Status {
		case "out":
			sum.OutCount++
		case "low":
			sum.LowCount++
		}
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"from": fromS, "to": toS, "timezone": reportTZ, "generated_at": time.Now().UTC(),
		"summary": sum, "items": items,
	})
}
