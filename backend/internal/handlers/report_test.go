package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
)

func (e *env) report(token, query string) (int, map[string]any) {
	e.t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/reports/daily"+query, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	middleware.Chain(http.HandlerFunc((&Report{DB: e.db}).Daily), middleware.Auth(secret),
		middleware.RequireRole(models.RoleAdmin)).ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func num(m map[string]any, k string) int64 { return int64(m[k].(float64)) }

func TestReport_DailyTotalsAndBoundaries(t *testing.T) {
	e := newEnv(t)
	tok := e.token(e.cashier, models.RoleCashier, 1)

	// 2026-12-10 09:30 WIB: 52.000 - 2.000 = 50.000 (cash). Kopi 2x (HPP 12.000), Roti 1x (HPP 9.000).
	a := e.sale("UABY-20261210-0001", e.cashier)
	// Qris oleh kasir lain: 1x Kopi = 18.000.
	b := e.sale("UABY-20261210-0002", e.cashier2)
	b.Items = []itemInput{{ProductID: e.p1, Barcode: "111", Name: "Kopi", Qty: 1, UnitPrice: 18000, CostPrice: 12000, LineTotal: 18000}}
	b.Subtotal, b.Discount, b.Total, b.Paid, b.Change = 18000, 0, 18000, 18000, 0
	b.Payments = []paymentInput{{Method: "qris", Amount: 18000}}
	// Batas hari: 23:59:59 WIB masih tanggal 10; 00:00:00 WIB tanggal 11 tidak masuk.
	late := e.sale("UABY-20261210-0003", e.cashier)
	late.SoldAt = "2026-12-10T23:59:59+07:00"
	next := e.sale("UABY-20261211-0001", e.cashier)
	next.SoldAt = "2026-12-11T00:00:00+07:00"
	// Sama dengan 2026-12-10 16:59:59 UTC = 23:59:59 WIB, ditulis dalam UTC.
	_, out, _ := e.post(tok, e.req(a, b, late, next))
	for i, r := range out.Results {
		if r.Status != statusCreated {
			t.Fatalf("hasil %d: %s %s", i, r.Status, r.Error)
		}
	}

	admin := e.token(e.admin, models.RoleAdmin, 1)
	code, rep := e.report(admin, "?date=2026-12-10")
	if code != 200 {
		t.Fatalf("code %d", code)
	}
	// a + b + late = 3 transaksi; total 50.000 + 18.000 + 50.000
	if num(rep, "sales_count") != 3 || num(rep, "total") != 118000 || num(rep, "discount") != 4000 {
		t.Fatalf("ringkasan salah: %v", rep)
	}
	// HPP: a: 2*12000+9000=33000; b: 12000; late: 33000 = 78000. Laba = 118000-78000 = 40000
	if num(rep, "cost") != 78000 || num(rep, "gross_profit") != 40000 {
		t.Fatalf("laba salah: cost=%v gp=%v", rep["cost"], rep["gross_profit"])
	}
	pay := rep["by_payment"].([]any)
	if len(pay) != 2 {
		t.Fatalf("by_payment: %v", pay)
	}
	first := pay[0].(map[string]any)
	if first["method"] != "cash" || num(first, "amount") != 100000 || num(first, "count") != 2 {
		t.Fatalf("cash: %v", first)
	}
	cashiers := rep["by_cashier"].([]any)
	if len(cashiers) != 2 || cashiers[0].(map[string]any)["name"] != "Sari" || num(cashiers[0].(map[string]any), "total") != 100000 {
		t.Fatalf("by_cashier: %v", cashiers)
	}
	top := rep["top_products"].([]any)
	kopi := top[0].(map[string]any)
	if kopi["name"] != "Kopi" || num(kopi, "qty") != 5 { // 2 + 1 + 2
		t.Fatalf("top: %v", top)
	}

	// Hari berikutnya hanya berisi transaksi 00:00.
	_, rep2 := e.report(admin, "?date=2026-12-11")
	if num(rep2, "sales_count") != 1 {
		t.Fatalf("hari 11: %v", rep2)
	}
}

func TestReport_EmptyDayReturnsZerosAndEmptyArrays(t *testing.T) {
	e := newEnv(t)
	_, rep := e.report(e.token(e.admin, models.RoleAdmin, 1), "?date=2026-01-01")
	if num(rep, "sales_count") != 0 || num(rep, "total") != 0 || num(rep, "gross_profit") != 0 {
		t.Fatalf("%v", rep)
	}
	for _, k := range []string{"by_payment", "by_cashier", "top_products", "shifts"} {
		arr, ok := rep[k].([]any)
		if !ok || len(arr) != 0 {
			t.Fatalf("%s harus larik kosong, got %v", k, rep[k])
		}
	}
}

func TestReport_StoreIsolationAuthAndBadDate(t *testing.T) {
	e := newEnv(t)
	tok := e.token(e.cashier, models.RoleCashier, 1)
	_, out, _ := e.post(tok, e.req(e.sale("UABY-20261210-0001", e.cashier)))
	want(t, out.Results[0], statusCreated)

	// Admin toko 2 tidak melihat penjualan toko 1.
	a2 := uuid.NewString()
	e.db.Create(&models.User{ID: a2, TenantID: 2, Username: "a2", Name: "A2", Role: models.RoleAdmin, PasswordHash: "x", Active: true})
	e.db.Create(&models.UserStore{UserID: a2, StoreID: 2})
	_, rep := e.report(e.token(a2, models.RoleAdmin, 2), "?date=2026-12-10")
	if num(rep, "sales_count") != 0 {
		t.Fatalf("bocor antar toko: %v", rep)
	}
	if code, _ := e.report(tok, "?date=2026-12-10"); code != 403 {
		t.Fatalf("kasir harus 403, got %d", code)
	}
	for _, q := range []string{"?date=10-12-2026", "?date=2026-02-30", "?date=abc"} {
		if code, _ := e.report(e.token(e.admin, models.RoleAdmin, 1), q); code != 400 {
			t.Fatalf("%s: %d, want 400", q, code)
		}
	}
}

func TestReport_ShiftsListWithDifference(t *testing.T) {
	e := newEnv(t)
	tok := e.token(e.cashier, models.RoleCashier, 1)
	open := okShift(e.cashier)
	closed := closeIt(okShift(e.cashier2))
	closed.OpenedAt = "2026-12-10T12:00:00+07:00"
	closed.ClosedAt = str("2026-12-10T20:00:00+07:00")
	e.postShifts(tok, shiftReq(open, closed))

	_, rep := e.report(e.token(e.admin, models.RoleAdmin, 1), "?date=2026-12-10")
	shifts := rep["shifts"].([]any)
	if len(shifts) != 2 {
		t.Fatalf("shifts: %v", shifts)
	}
	s0, s1 := shifts[0].(map[string]any), shifts[1].(map[string]any)
	if s0["cashier_name"] != "Sari" || s0["difference"] != nil || s0["closed_at"] != nil {
		t.Fatalf("shift terbuka: %v", s0)
	}
	if s1["cashier_name"] != "Budi" || num(s1, "difference") != -5000 {
		t.Fatalf("shift tertutup: %v", s1)
	}
}

func TestReport_RangeDailyBreakdownAndValidation(t *testing.T) {
	e := newEnv(t)
	tok := e.token(e.cashier, models.RoleCashier, 1)
	a := e.sale("UABY-20261209-0001", e.cashier)
	a.SoldAt = "2026-12-09T10:00:00+07:00"
	b := e.sale("UABY-20261211-0001", e.cashier)
	b.SoldAt = "2026-12-11T00:00:00+07:00"
	c := e.sale("UABY-20261213-0001", e.cashier) // di luar rentang
	c.SoldAt = "2026-12-13T10:00:00+07:00"
	_, out, _ := e.post(tok, e.req(a, b, c))
	for i, r := range out.Results {
		if r.Status != statusCreated {
			t.Fatalf("hasil %d: %s %s", i, r.Status, r.Error)
		}
	}
	admin := e.token(e.admin, models.RoleAdmin, 1)
	code, rep := e.report(admin, "?from=2026-12-09&to=2026-12-12")
	if code != 200 || rep["from"] != "2026-12-09" || rep["to"] != "2026-12-12" {
		t.Fatalf("%d %v", code, rep)
	}
	if num(rep, "sales_count") != 2 || num(rep, "total") != 100000 || num(rep, "gross_profit") != 100000-66000 {
		t.Fatalf("ringkasan rentang: %v", rep)
	}
	daily := rep["daily"].([]any)
	if len(daily) != 4 {
		t.Fatalf("daily harus 4 hari: %v", daily)
	}
	counts := []int64{1, 0, 1, 0}
	var sum int64
	for i, d := range daily {
		row := d.(map[string]any)
		if num(row, "sales_count") != counts[i] {
			t.Fatalf("hari %d: %v", i, row)
		}
		sum += num(row, "total")
	}
	if sum != 100000 || daily[1].(map[string]any)["date"] != "2026-12-10" {
		t.Fatalf("jumlah per hari: %d %v", sum, daily)
	}
	// Hari tunggal lewat date= tetap memberi satu baris daily.
	_, one := e.report(admin, "?date=2026-12-09")
	if len(one["daily"].([]any)) != 1 || num(one, "sales_count") != 1 {
		t.Fatalf("date=: %v", one)
	}
	for _, q := range []string{"?from=2026-12-12&to=2026-12-09", "?from=2025-01-01&to=2026-12-10", "?from=abc&to=2026-12-10"} {
		if code, _ := e.report(admin, q); code != 400 {
			t.Fatalf("%s: %d, want 400", q, code)
		}
	}
	if code, _ := e.report(admin, "?from=2026-01-01&to=2026-12-31"); code != 200 {
		t.Fatalf("365 hari harus lolos")
	}
}
