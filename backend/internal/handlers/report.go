package handlers

import (
	"net/http"
	"time"
	_ "time/tzdata" // zona Asia/Jakarta tersedia walau server tidak punya tzdata

	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"kasirgesit/internal/httpx"
	"kasirgesit/internal/middleware"
)

// Kontrak lengkap: backend/doc/api.md (GET /api/reports/daily).

const reportTZ = "Asia/Jakarta"

// Jumlah hari maksimum dalam satu laporan rentang (selisih from..to).
const maxReportDays = 365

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

type dayRow struct {
	Date         string `json:"date"`
	SalesCount   int64  `json:"sales_count"`
	Total        int64  `json:"total"`
	Discount     int64  `json:"discount"`
	Cost         int64  `json:"cost"`
	GrossProfit  int64  `json:"gross_profit"`
	ReturnsTotal int64  `json:"returns_total"`
	WriteoffLoss int64  `json:"writeoff_loss"`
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
	CashRefunds  int64      `json:"cash_refunds"`
}

func (h *Report) Daily(w http.ResponseWriter, r *http.Request) {
	loc, err := time.LoadLocation(reportTZ)
	if err != nil {
		log.Errorf("report: zona waktu: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
		return
	}
	const layout = "2006-01-02"
	fromS, toS, start, end, ok := parseRange(w, r, loc)
	if !ok {
		return
	}
	day := fromS
	claims, _ := middleware.FromContext(r.Context())
	store := claims.StoreID

	fail := func(err error) {
		log.Errorf("report: %v", err)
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

	// Rincian per hari (Asia/Jakarta); hari tanpa transaksi diisi 0 di bawah.
	var perDay []struct {
		Day      string
		Count    int64
		Total    int64
		Discount int64
	}
	if err := h.DB.Raw(`SELECT to_char(sold_at AT TIME ZONE ?, 'YYYY-MM-DD') AS day, COUNT(*) AS count,
			COALESCE(SUM(total),0) AS total, COALESCE(SUM(discount),0) AS discount
		FROM sales WHERE store_id = ? AND status = 'completed' AND sold_at >= ? AND sold_at < ?
		GROUP BY 1`, reportTZ, store, start, end).Scan(&perDay).Error; err != nil {
		fail(err)
		return
	}
	var perDayCost []struct {
		Day  string
		Cost int64
	}
	if err := h.DB.Raw(`SELECT to_char(s.sold_at AT TIME ZONE ?, 'YYYY-MM-DD') AS day, COALESCE(SUM(si.qty * si.cost_price),0) AS cost
		FROM sale_items si JOIN sales s ON s.id = si.sale_id
		WHERE s.store_id = ? AND s.status = 'completed' AND s.sold_at >= ? AND s.sold_at < ?
		GROUP BY 1`, reportTZ, store, start, end).Scan(&perDayCost).Error; err != nil {
		fail(err)
		return
	}
	byDay := map[string]*dayRow{}
	daily := []dayRow{}
	for d := start; d.Before(end); d = d.AddDate(0, 0, 1) {
		daily = append(daily, dayRow{Date: d.Format(layout)})
	}
	for i := range daily {
		byDay[daily[i].Date] = &daily[i]
	}
	for _, p := range perDay {
		if d := byDay[p.Day]; d != nil {
			d.SalesCount, d.Total, d.Discount = p.Count, p.Total, p.Discount
		}
	}
	for _, p := range perDayCost {
		if d := byDay[p.Day]; d != nil {
			d.Cost = p.Cost
		}
	}
	for i := range daily {
		daily[i].GrossProfit = daily[i].Total - daily[i].Cost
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
	// Retur tunai yang kas keluarnya dibebankan ke shift (tahap 11): expected_cash dari perangkat tidak memuatnya.
	if len(shifts) > 0 {
		shiftIDs := make([]string, len(shifts))
		for i, s := range shifts {
			shiftIDs[i] = s.ID
		}
		var refunds []struct {
			ShiftID string
			Total   int64
		}
		if err := h.DB.Raw(`SELECT shift_id::text AS shift_id, COALESCE(SUM(total), 0) AS total FROM sale_returns
			WHERE store_id = ? AND method = 'cash' AND shift_id IN ? GROUP BY shift_id`, store, shiftIDs).Scan(&refunds).Error; err != nil {
			fail(err)
			return
		}
		byShift := map[string]int64{}
		for _, rf := range refunds {
			byShift[rf.ShiftID] = rf.Total
		}
		for i := range shifts {
			shifts[i].CashRefunds = byShift[shifts[i].ID]
		}
	}
	for i := range shifts {
		if shifts[i].ExpectedCash != nil && shifts[i].CountedCash != nil {
			d := *shifts[i].CountedCash - (*shifts[i].ExpectedCash - shifts[i].CashRefunds)
			shifts[i].Difference = &d
		}
	}

	// Retur (tahap 11): dihitung pada tanggal retur dibuat, terpisah dari angka penjualan.
	var rsum struct{ Count, Total int64 }
	if err := h.DB.Raw(`SELECT COUNT(*) AS count, COALESCE(SUM(total), 0) AS total FROM sale_returns
		WHERE store_id = ? AND created_at >= ? AND created_at < ?`, store, start, end).Scan(&rsum).Error; err != nil {
		fail(err)
		return
	}
	var returnsCost int64
	if err := h.DB.Raw(`SELECT COALESCE(SUM(i.qty * i.cost_price), 0) FROM sale_return_items i JOIN sale_returns r ON r.id = i.return_id
		WHERE r.store_id = ? AND i.restock = true AND r.created_at >= ? AND r.created_at < ?`, store, start, end).Scan(&returnsCost).Error; err != nil {
		fail(err)
		return
	}
	returnsByPayment := []paymentRow{}
	if err := h.DB.Raw(`SELECT method AS method, COUNT(*) AS count, COALESCE(SUM(total), 0) AS amount FROM sale_returns
		WHERE store_id = ? AND created_at >= ? AND created_at < ? GROUP BY method ORDER BY amount DESC, method`, store, start, end).Scan(&returnsByPayment).Error; err != nil {
		fail(err)
		return
	}
	var perDayReturns []struct {
		Day   string
		Total int64
	}
	if err := h.DB.Raw(`SELECT to_char(created_at AT TIME ZONE ?, 'YYYY-MM-DD') AS day, COALESCE(SUM(total), 0) AS total FROM sale_returns
		WHERE store_id = ? AND created_at >= ? AND created_at < ? GROUP BY 1`, reportTZ, store, start, end).Scan(&perDayReturns).Error; err != nil {
		fail(err)
		return
	}
	for _, p := range perDayReturns {
		if d := byDay[p.Day]; d != nil {
			d.ReturnsTotal = p.Total
		}
	}

	// Kerugian barang rusak/kedaluwarsa (tahap 22): menurut tanggal disetujui.
	var wsum struct{ Count, Loss int64 }
	if err := h.DB.Raw(`SELECT COUNT(*) AS count, COALESCE(SUM(loss), 0) AS loss FROM stock_writeoffs
		WHERE store_id = ? AND status = 'approved' AND decided_at >= ? AND decided_at < ?`, store, start, end).Scan(&wsum).Error; err != nil {
		fail(err)
		return
	}
	var perDayLoss []struct {
		Day  string
		Loss int64
	}
	if err := h.DB.Raw(`SELECT to_char(decided_at AT TIME ZONE ?, 'YYYY-MM-DD') AS day, COALESCE(SUM(loss), 0) AS loss FROM stock_writeoffs
		WHERE store_id = ? AND status = 'approved' AND decided_at >= ? AND decided_at < ? GROUP BY 1`, reportTZ, store, start, end).Scan(&perDayLoss).Error; err != nil {
		fail(err)
		return
	}
	for _, p := range perDayLoss {
		if d := byDay[p.Day]; d != nil {
			d.WriteoffLoss = p.Loss
		}
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"writeoff_count": wsum.Count, "writeoff_loss": wsum.Loss,
		"profit_after_writeoff": sum.Total - cost - rsum.Total + returnsCost - wsum.Loss,
		"date":                  day, "from": fromS, "to": toS, "timezone": reportTZ, "daily": daily,
		"sales_count": sum.Count, "total": sum.Total, "discount": sum.Discount,
		"cost": cost, "gross_profit": sum.Total - cost,
		"returns_count": rsum.Count, "returns_total": rsum.Total, "returns_cost": returnsCost,
		"net_total": sum.Total - rsum.Total, "net_profit": sum.Total - cost - rsum.Total + returnsCost,
		"returns_by_payment": returnsByPayment,
		"by_payment":         byPayment, "by_cashier": byCashier, "top_products": top, "shifts": shifts,
	})
}

// parseRange membaca from/to (atau date) dengan aturan yang sama untuk semua laporan.
// Bila tidak valid, menulis 400 dan mengembalikan ok=false. end adalah awal hari setelah `to`.
func parseRange(w http.ResponseWriter, r *http.Request, loc *time.Location) (fromS, toS string, start, end time.Time, ok bool) {
	const layout = "2006-01-02"
	q := r.URL.Query()
	today := time.Now().In(loc).Format(layout)
	fromS, toS = q.Get("from"), q.Get("to")
	if d := q.Get("date"); d != "" && fromS == "" && toS == "" {
		fromS, toS = d, d
	}
	if fromS == "" && toS == "" {
		fromS, toS = today, today
	} else if fromS == "" {
		fromS = toS
	} else if toS == "" {
		toS = fromS
	}
	start, err1 := time.ParseInLocation(layout, fromS, loc)
	last, err2 := time.ParseInLocation(layout, toS, loc)
	if err1 != nil || err2 != nil || start.Format(layout) != fromS || last.Format(layout) != toS {
		httpx.Error(w, http.StatusBadRequest, "Tanggal tidak valid. Gunakan format TTTT-BB-HH, misalnya 2026-12-10.")
		return
	}
	if last.Before(start) {
		httpx.Error(w, http.StatusBadRequest, "Tanggal Sampai tidak boleh sebelum tanggal Dari. Perbaiki rentang tanggal Anda.")
		return
	}
	if last.Sub(start) > maxReportDays*24*time.Hour {
		httpx.Error(w, http.StatusBadRequest, "Rentang terlalu panjang. Pilih maksimal 1 tahun (366 hari).")
		return
	}
	return fromS, toS, start, last.AddDate(0, 0, 1), true
}
