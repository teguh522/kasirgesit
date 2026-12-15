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
	ProductID         string `json:"product_id"`
	Barcode           string `json:"barcode"`
	Name              string `json:"name"`
	Category          string `json:"category"`
	Unit              string `json:"unit"`
	Stock             int64  `json:"stock"`
	MinStock          int64  `json:"min_stock"`
	CostPrice         int64  `json:"cost_price"`
	SellPrice         int64  `json:"sell_price"`
	StockValue        int64  `json:"stock_value"`
	Status            string `json:"status"`
	SoldQty           int64  `json:"sold_qty"`
	Restock           int64  `json:"restock_qty"`
	Adjustment        int64  `json:"adjustment_qty"`
	ReturnQty         int64  `json:"return_qty"`
	SupplierReturnQty int64  `json:"supplier_return_qty"`
	WriteoffQty       int64  `json:"writeoff_qty"`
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
			COALESCE(m.sold, 0) AS sold_qty, COALESCE(m.restock, 0) AS restock, COALESCE(m.adjustment, 0) AS adjustment, COALESCE(m.returned, 0) AS return_qty, COALESCE(m.supplier_returned, 0) AS supplier_return_qty, COALESCE(m.writeoff, 0) AS writeoff_qty
		FROM products p
		LEFT JOIN (
			SELECT product_id,
				SUM(CASE WHEN reason = 'sale' THEN -qty_change ELSE 0 END) AS sold,
				SUM(CASE WHEN reason = 'restock' THEN qty_change ELSE 0 END) AS restock,
				SUM(CASE WHEN reason = 'adjustment' THEN qty_change ELSE 0 END) AS adjustment,
				SUM(CASE WHEN reason = 'return' THEN qty_change ELSE 0 END) AS returned,
				SUM(CASE WHEN reason = 'supplier_return' THEN -qty_change ELSE 0 END) AS supplier_returned,
				SUM(CASE WHEN reason = 'writeoff' THEN -qty_change ELSE 0 END) AS writeoff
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

	type srRow struct {
		Resolution string `json:"resolution"`
		Count      int64  `json:"count"`
		Qty        int64  `json:"qty"`
		Total      int64  `json:"total"`
	}
	byRes := []srRow{}
	if err := h.DB.Raw(`SELECT r.resolution AS resolution, COUNT(*) AS count, COALESCE(SUM(q.qty), 0) AS qty, COALESCE(SUM(r.total), 0) AS total
		FROM supplier_returns r
		LEFT JOIN (SELECT return_id, SUM(qty) AS qty FROM supplier_return_items GROUP BY return_id) q ON q.return_id = r.id
		WHERE r.store_id = ? AND r.created_at >= ? AND r.created_at < ?
		GROUP BY r.resolution
		ORDER BY CASE r.resolution WHEN 'refund' THEN 0 WHEN 'credit' THEN 1 ELSE 2 END`, store, start, end).Scan(&byRes).Error; err != nil {
		log.Errorf("report: retur supplier: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
		return
	}
	supRet := srRow{}
	for _, r := range byRes {
		supRet.Count += r.Count
		supRet.Qty += r.Qty
		supRet.Total += r.Total
	}

	type woRow struct {
		Reason string `json:"reason"`
		Count  int64  `json:"count"`
		Qty    int64  `json:"qty"`
		Loss   int64  `json:"loss"`
	}
	woByReason := []woRow{}
	if err := h.DB.Raw(`SELECT reason AS reason, COUNT(*) AS count, COALESCE(SUM(approved_qty), 0) AS qty, COALESCE(SUM(loss), 0) AS loss
		FROM stock_writeoffs WHERE store_id = ? AND status = 'approved' AND decided_at >= ? AND decided_at < ?
		GROUP BY reason ORDER BY CASE reason WHEN 'damaged' THEN 0 WHEN 'expired' THEN 1 ELSE 2 END`, store, start, end).Scan(&woByReason).Error; err != nil {
		log.Errorf("report: barang rusak: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
		return
	}
	woSum := woRow{}
	for _, r := range woByReason {
		woSum.Count += r.Count
		woSum.Qty += r.Qty
		woSum.Loss += r.Loss
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"writeoffs": map[string]any{"count": woSum.Count, "qty": woSum.Qty, "loss": woSum.Loss, "by_reason": woByReason},
		"from":      fromS, "to": toS, "timezone": reportTZ, "generated_at": time.Now().UTC(),
		"summary": sum, "supplier_returns": map[string]any{"count": supRet.Count, "qty": supRet.Qty, "total": supRet.Total, "by_resolution": byRes},
		"items": items,
	})
}
