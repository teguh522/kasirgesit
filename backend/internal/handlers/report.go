package handlers

import (
	"log"
	"net/http"
	"time"
	_ "time/tzdata" // zona Asia/Jakarta tersedia walau server tidak punya tzdata

	"gorm.io/gorm"

	"kasirgesit/internal/httpx"
	"kasirgesit/internal/middleware"
)

// Kontrak lengkap: backend/doc/api.md (GET /api/reports/daily).

const reportTZ = "Asia/Jakarta"

type Report struct {
	DB *gorm.DB
}

type paymentRow struct {
	Method string `json:"method"`
	Count  int64  `json:"count"`
	Amount int64  `json:"amount"`
}

type cashierRow struct {
	CashierID  string `json:"cashier_id"`
	Name       string `json:"name"`
	SalesCount int64  `json:"sales_count"`
	Total      int64  `json:"total"`
}

type productRow struct {
	ProductID string `json:"product_id"`
	Name      string `json:"name"`
	Qty       int64  `json:"qty"`
	Revenue   int64  `json:"revenue"`
}

type shiftRow struct {
	ID           string     `json:"id"`
	CashierName  string     `json:"cashier_name"`
	DeviceID     string     `json:"device_id"`
	OpenedAt     time.Time  `json:"opened_at"`
	ClosedAt     *time.Time `json:"closed_at"`
	OpeningCash  int64      `json:"opening_cash"`
	ExpectedCash *int64     `json:"expected_cash"`
	CountedCash  *int64     `json:"counted_cash"`
	Difference   *int64     `json:"difference"`
	Note         string     `json:"note"`
}

func (h *Report) Daily(w http.ResponseWriter, r *http.Request) {
	loc, err := time.LoadLocation(reportTZ)
	if err != nil {
		log.Printf("report: zona waktu: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
		return
	}
	day := time.Now().In(loc).Format("2006-01-02")
	if q := r.URL.Query().Get("date"); q != "" {
		day = q
	}
	start, err := time.ParseInLocation("2006-01-02", day, loc)
	if err != nil || start.Format("2006-01-02") != day {
		httpx.Error(w, http.StatusBadRequest, "Tanggal tidak valid. Gunakan format TTTT-BB-HH, misalnya 2026-12-10.")
		return
	}
	end := start.AddDate(0, 0, 1)
	claims, _ := middleware.FromContext(r.Context())
	store := claims.StoreID

	fail := func(err error) {
		log.Printf("report: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
	}

	var sum struct{ Count, Total, Discount int64 }
	if err := h.DB.Raw(`SELECT COUNT(*) AS count, COALESCE(SUM(total),0) AS total, COALESCE(SUM(discount),0) AS discount
		FROM sales WHERE store_id = ? AND status = 'completed' AND sold_at >= ? AND sold_at < ?`, store, start, end).Scan(&sum).Error; err != nil {
		fail(err)
		return
	}
	var cost int64
	if err := h.DB.Raw(`SELECT COALESCE(SUM(si.qty * si.cost_price),0)
		FROM sale_items si JOIN sales s ON s.id = si.sale_id
		WHERE s.store_id = ? AND s.status = 'completed' AND s.sold_at >= ? AND s.sold_at < ?`, store, start, end).Scan(&cost).Error; err != nil {
		fail(err)
		return
	}

	byPayment := []paymentRow{}
	if err := h.DB.Raw(`SELECT p.method AS method, COUNT(DISTINCT p.sale_id) AS count, COALESCE(SUM(p.amount),0) AS amount
		FROM payments p JOIN sales s ON s.id = p.sale_id
		WHERE s.store_id = ? AND s.status = 'completed' AND s.sold_at >= ? AND s.sold_at < ?
		GROUP BY p.method ORDER BY amount DESC, method`, store, start, end).Scan(&byPayment).Error; err != nil {
		fail(err)
		return
	}

	byCashier := []cashierRow{}
	if err := h.DB.Raw(`SELECT s.cashier_id AS cashier_id, COALESCE(u.name, '') AS name, COUNT(*) AS sales_count, COALESCE(SUM(s.total),0) AS total
		FROM sales s LEFT JOIN users u ON u.id = s.cashier_id
		WHERE s.store_id = ? AND s.status = 'completed' AND s.sold_at >= ? AND s.sold_at < ?
		GROUP BY s.cashier_id, u.name ORDER BY total DESC, name`, store, start, end).Scan(&byCashier).Error; err != nil {
		fail(err)
		return
	}

	top := []productRow{}
	if err := h.DB.Raw(`SELECT si.product_id AS product_id, MAX(si.name) AS name, SUM(si.qty) AS qty, SUM(si.line_total) AS revenue
		FROM sale_items si JOIN sales s ON s.id = si.sale_id
		WHERE s.store_id = ? AND s.status = 'completed' AND s.sold_at >= ? AND s.sold_at < ?
		GROUP BY si.product_id ORDER BY qty DESC, revenue DESC, name LIMIT 10`, store, start, end).Scan(&top).Error; err != nil {
		fail(err)
		return
	}

	shifts := []shiftRow{}
	if err := h.DB.Raw(`SELECT sh.id AS id, COALESCE(u.name, '') AS cashier_name, sh.device_id AS device_id, sh.opened_at AS opened_at,
			sh.closed_at AS closed_at, sh.opening_cash AS opening_cash, sh.expected_cash AS expected_cash,
			sh.counted_cash AS counted_cash, sh.note AS note
		FROM shifts sh LEFT JOIN users u ON u.id = sh.cashier_id
		WHERE sh.store_id = ? AND sh.opened_at >= ? AND sh.opened_at < ?
		ORDER BY sh.opened_at`, store, start, end).Scan(&shifts).Error; err != nil {
		fail(err)
		return
	}
	for i := range shifts {
		if shifts[i].ExpectedCash != nil && shifts[i].CountedCash != nil {
			d := *shifts[i].CountedCash - *shifts[i].ExpectedCash
			shifts[i].Difference = &d
		}
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"date": day, "timezone": reportTZ,
		"sales_count": sum.Count, "total": sum.Total, "discount": sum.Discount,
		"cost": cost, "gross_profit": sum.Total - cost,
		"by_payment": byPayment, "by_cashier": byCashier, "top_products": top, "shifts": shifts,
	})
}
