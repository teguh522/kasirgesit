package handlers

import (
	"strings"
	"testing"

	"kasirgesit/internal/audit"
	"kasirgesit/internal/models"
)

func (e *env) priceBelowLogs() []models.ActivityLog {
	var rows []models.ActivityLog
	e.db.Where("action = ?", audit.SalePriceBelow).Find(&rows)
	return rows
}

// cost_price dari klien tidak dipercaya: server memakai harga modal produk.
func TestSync_CostPriceComesFromServer(t *testing.T) {
	e := newEnv(t)
	s := e.sale("UABY-20261210-0101", e.cashier)
	s.Items[0].CostPrice = 1 // klien berbohong
	s.Items[1].CostPrice = 0
	code, out, body := e.post(e.token(e.cashier, models.RoleCashier, 1), e.req(s))
	if code != 200 {
		t.Fatalf("code %d: %s", code, body)
	}
	want(t, out.Results[0], statusCreated)
	var items []models.SaleItem
	e.db.Where("sale_id = ?", s.ID).Order("name").Find(&items)
	if len(items) != 2 || items[0].CostPrice != 12000 || items[1].CostPrice != 9000 {
		t.Fatalf("HPP harus dari produk (Kopi 12000, Roti 9000): %+v", items)
	}
	if n := len(e.priceBelowLogs()); n != 0 {
		t.Fatalf("harga sama dengan produk tidak boleh dicatat, dapat %d", n)
	}
}

// Harga di bawah harga produk: tetap diterima, dicatat satu kali per transaksi, atas nama pengirim.
func TestSync_PriceBelowIsAcceptedAndLoggedOncePerSale(t *testing.T) {
	e := newEnv(t)
	s := e.sale("UABY-20261210-0102", e.cashier)
	s.Items[0].UnitPrice, s.Items[0].LineTotal = 9000, 18000 // Kopi 9.000 < 18.000
	s.Items[1].UnitPrice, s.Items[1].LineTotal = 8000, 8000  // Roti 8.000 < 16.000
	s.Subtotal, s.Discount, s.Total, s.Paid, s.Change = 26000, 0, 26000, 26000, 0
	s.Payments[0].Amount = 26000
	code, out, body := e.post(e.token(e.cashier, models.RoleCashier, 1), e.req(s))
	if code != 200 {
		t.Fatalf("code %d: %s", code, body)
	}
	want(t, out.Results[0], statusCreated)
	logs := e.priceBelowLogs()
	if len(logs) != 1 {
		t.Fatalf("harus 1 catatan per transaksi, dapat %d", len(logs))
	}
	l := logs[0]
	if l.UserID != e.cashier || l.Role != models.RoleCashier || l.StoreID != 1 || l.TenantID != 1 || l.EntityID != s.ID {
		t.Fatalf("pelaku/entitas salah: %+v", l)
	}
	for _, sub := range []string{"UABY-20261210-0102", "2 barang", "Kopi (Rp 9.000 < Rp 18.000)", "Roti (Rp 8.000 < Rp 16.000)"} {
		if !strings.Contains(l.Summary, sub) {
			t.Errorf("ringkasan harus memuat %q: %s", sub, l.Summary)
		}
	}

	// Kirim ulang (duplikat) tidak mencatat lagi.
	if _, out2, _ := e.post(e.token(e.cashier, models.RoleCashier, 1), e.req(s)); out2.Results[0].Status != statusDuplicate {
		t.Fatalf("kirim ulang harus duplicate: %+v", out2.Results[0])
	}
	if n := len(e.priceBelowLogs()); n != 1 {
		t.Fatalf("duplikat tidak boleh menambah catatan: %d", n)
	}
}

// Harga lebih tinggi dari harga produk (katalog offline basi ke arah naik) tidak dicatat.
func TestSync_PriceAboveNotLogged(t *testing.T) {
	e := newEnv(t)
	s := e.sale("UABY-20261210-0103", e.cashier)
	s.Items[0].UnitPrice, s.Items[0].LineTotal = 20000, 40000
	s.Subtotal, s.Discount, s.Total, s.Paid, s.Change = 56000, 0, 56000, 56000, 0
	s.Payments[0].Amount = 56000
	if _, out, body := e.post(e.token(e.cashier, models.RoleCashier, 1), e.req(s)); out.Results[0].Status != statusCreated {
		t.Fatalf("%s", body)
	}
	if n := len(e.priceBelowLogs()); n != 0 {
		t.Fatalf("harga lebih tinggi tidak dicatat: %d", n)
	}
}
