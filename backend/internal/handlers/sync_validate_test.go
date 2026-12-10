package handlers

import (
	"strings"
	"testing"
)

const (
	tID   = "11111111-1111-4111-8111-111111111111"
	tCash = "22222222-2222-4222-8222-222222222222"
	tProd = "33333333-3333-4333-8333-333333333333"
)

func okSale() saleInput {
	return saleInput{
		ID: tID, ReceiptNo: "UABY-20261210-0001", CashierID: tCash, SoldAt: "2026-12-10T09:30:00+07:00",
		Subtotal: 52000, Discount: 2000, Total: 50000, Paid: 100000, Change: 50000,
		Items: []itemInput{
			{ProductID: tProd, Barcode: "1", Name: "Kopi", Qty: 2, UnitPrice: 18000, CostPrice: 12000, LineTotal: 36000},
			{ProductID: "44444444-4444-4444-8444-444444444444", Barcode: "2", Name: "Roti", Qty: 1, UnitPrice: 16000, LineTotal: 16000},
		},
		Payments: []paymentInput{{Method: "cash", Amount: 50000}},
	}
}

func TestValidateSale_Valid(t *testing.T) {
	in := okSale()
	soldAt, msg := validateSale(&in)
	if msg != "" {
		t.Fatalf("seharusnya valid, got %q", msg)
	}
	if soldAt.UTC().Format("2006-01-02T15:04:05Z") != "2026-12-10T02:30:00Z" {
		t.Fatalf("waktu salah: %v", soldAt)
	}
}

func TestValidateSale_AcceptsJSDateISOString(t *testing.T) {
	in := okSale()
	in.SoldAt = "2026-12-10T02:30:00.123Z" // keluaran Date.toISOString() di browser
	if _, msg := validateSale(&in); msg != "" {
		t.Fatalf("got %q", msg)
	}
}

func TestValidateSale_NormalizesUUIDCase(t *testing.T) {
	in := okSale()
	in.ID = strings.ToUpper(tID)
	if _, msg := validateSale(&in); msg != "" || in.ID != tID {
		t.Fatalf("id harus dinormalkan ke huruf kecil: %q (%q)", in.ID, msg)
	}
}

func TestValidateSale_QRISExact(t *testing.T) {
	in := okSale()
	in.Paid, in.Change = 50000, 0
	in.Payments = []paymentInput{{Method: "qris", Amount: 50000}}
	if _, msg := validateSale(&in); msg != "" {
		t.Fatalf("QRIS pas harus valid, got %q", msg)
	}
}

func TestValidateSale_Rejects(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*saleInput)
		want   string
	}{
		{"id bukan uuid", func(s *saleInput) { s.ID = "abc" }, "ID transaksi"},
		{"nomor struk kosong", func(s *saleInput) { s.ReceiptNo = "  " }, "Nomor struk"},
		{"nomor struk terlalu panjang", func(s *saleInput) { s.ReceiptNo = strings.Repeat("A", 41) }, "Nomor struk"},
		{"waktu salah format", func(s *saleInput) { s.SoldAt = "kemarin" }, "Waktu"},
		{"kasir bukan uuid", func(s *saleInput) { s.CashierID = "x" }, "ID kasir"},
		{"shift bukan uuid", func(s *saleInput) { v := "abc"; s.ShiftID = &v }, "ID shift"},
		{"tanpa item", func(s *saleInput) { s.Items = nil }, "1 sampai"},
		{"item terlalu banyak", func(s *saleInput) {
			it := s.Items[0]
			s.Items = make([]itemInput, 201)
			for i := range s.Items {
				s.Items[i] = it
			}
		}, "1 sampai"},
		{"produk bukan uuid", func(s *saleInput) { s.Items[0].ProductID = "p1" }, "ID produk"},
		{"nama kosong", func(s *saleInput) { s.Items[0].Name = "" }, "Nama produk"},
		{"qty nol", func(s *saleInput) { s.Items[0].Qty = 0 }, "Jumlah"},
		{"qty melebihi batas", func(s *saleInput) { s.Items[0].Qty = 10000 }, "Jumlah"},
		{"harga minus", func(s *saleInput) { s.Items[0].UnitPrice = -1 }, "uang pada item"},
		{"line_total salah", func(s *saleInput) { s.Items[0].LineTotal = 35999 }, "Total pada item 1"},
		{"diskon item melebihi harga", func(s *saleInput) { s.Items[0].Discount = 99999999 }, "Diskon pada item"},
		{"subtotal salah", func(s *saleInput) { s.Subtotal = 51000 }, "Subtotal"},
		{"diskon melebihi subtotal", func(s *saleInput) { s.Discount = 60000 }, "Diskon melebihi"},
		{"total salah", func(s *saleInput) { s.Total = 52000 }, "Total tidak cocok"},
		{"uang di atas batas", func(s *saleInput) { s.Paid = maxMoney + 1 }, "Nilai uang"},
		{"tanpa pembayaran", func(s *saleInput) { s.Payments = nil }, "1 sampai 3"},
		{"metode tidak dikenal", func(s *saleInput) { s.Payments[0].Method = "kripto" }, "tidak dikenal"},
		{"jumlah pembayaran salah", func(s *saleInput) { s.Payments[0].Amount = 49999 }, "Jumlah pembayaran"},
		{"uang kurang", func(s *saleInput) { s.Paid, s.Change = 49000, 0 }, "kurang dari total"},
		{"kembalian salah", func(s *saleInput) { s.Change = 1 }, "Kembalian"},
		{"non-tunai tidak pas", func(s *saleInput) {
			s.Payments[0].Method = "qris"
		}, "non-tunai"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := okSale()
			c.mutate(&in)
			_, msg := validateSale(&in)
			if msg == "" {
				t.Fatalf("seharusnya ditolak")
			}
			if !strings.Contains(msg, c.want) {
				t.Fatalf("pesan %q tidak memuat %q", msg, c.want)
			}
		})
	}
}
