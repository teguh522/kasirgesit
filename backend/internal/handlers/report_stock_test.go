package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
)

func (e *env) stockReport(token, query string) (int, map[string]any) {
	e.t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/reports/stock"+query, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	middleware.Chain(http.HandlerFunc((&Report{DB: e.db}).Stock), middleware.Auth(secret),
		middleware.RequireRole(models.RoleAdmin)).ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestReport_StockStatusValuesAndMovements(t *testing.T) {
	e := newEnv(t)
	cashier := e.token(e.cashier, models.RoleCashier, 1)
	// Penjualan a: Kopi 2x dan Roti 1x -> Kopi 10-2=8, Roti 5-1=4.
	_, out, _ := e.post(cashier, e.req(e.sale("UABY-20261210-0001", e.cashier)))
	want(t, out.Results[0], statusCreated)
	e.db.Model(&models.Product{}).Where("id = ?", e.p1).Updates(map[string]any{"cost_price": 12000, "min_stock": 5})
	e.db.Model(&models.Product{}).Where("id = ?", e.p2).Updates(map[string]any{"cost_price": 9000, "min_stock": 4})
	// Barang masuk Kopi +20 (kartu stok), produk ketiga habis, produk keempat minus.
	e.db.Create(&models.StockMovement{StoreID: 1, ProductID: e.p1, QtyChange: 20, Reason: models.ReasonRestock})
	e.db.Model(&models.Product{}).Where("id = ?", e.p1).Update("stock", 28)
	e.db.Create(&models.Product{ID: "00000000-0000-0000-0000-0000000000a1", StoreID: 1, Barcode: "444", Name: "Abu", CostPrice: 1000, SellPrice: 2000, Stock: -3, Active: true})
	e.db.Create(&models.Product{ID: "00000000-0000-0000-0000-0000000000a2", StoreID: 1, Barcode: "555", Name: "Nonaktif", Stock: 7, Active: true})
	e.db.Model(&models.Product{}).Where("barcode = ?", "555").Update("active", false)

	admin := e.token(e.admin, models.RoleAdmin, 1)
	code, rep := e.stockReport(admin, "")
	if code != 200 {
		t.Fatalf("code %d %v", code, rep)
	}
	items := rep["items"].([]any)
	if len(items) != 3 { // Kopi, Roti, Abu (nonaktif, dihapus, toko lain tidak ikut)
		t.Fatalf("jumlah item: %d %v", len(items), items)
	}
	row := func(i int) map[string]any { return items[i].(map[string]any) }
	// Urutan: out (Abu), low (Roti: 4 <= 4), ok (Kopi).
	if row(0)["name"] != "Abu" || row(0)["status"] != "out" || num(row(0), "stock_value") != 0 {
		t.Fatalf("abu: %v", row(0))
	}
	if row(1)["name"] != "Roti" || row(1)["status"] != "low" || num(row(1), "sold_qty") != 1 || num(row(1), "stock_value") != 36000 {
		t.Fatalf("roti: %v", row(1))
	}
	if row(2)["name"] != "Kopi" || row(2)["status"] != "ok" || num(row(2), "sold_qty") != 2 || num(row(2), "restock_qty") != 20 || num(row(2), "stock_value") != 28*12000 {
		t.Fatalf("kopi: %v", row(2))
	}
	sum := rep["summary"].(map[string]any)
	if num(sum, "product_count") != 3 || num(sum, "out_count") != 1 || num(sum, "low_count") != 1 || num(sum, "total_stock") != 32 {
		t.Fatalf("ringkasan: %v", sum)
	}
	if num(sum, "cost_value") != 36000+28*12000 || num(sum, "sell_value") != 4*16000+28*18000 {
		t.Fatalf("nilai: %v", sum)
	}

	// Rentang di masa lalu: stok tetap, pergerakan nol.
	_, old := e.stockReport(admin, "?from=2020-01-01&to=2020-01-31")
	if num(old["items"].([]any)[2].(map[string]any), "sold_qty") != 0 {
		t.Fatalf("rentang lama: %v", old["items"])
	}
	// Kasir ditolak, tanggal buruk 400, toko lain tidak melihat produk toko 1.
	if code, _ := e.stockReport(cashier, ""); code != 403 {
		t.Fatalf("kasir: %d", code)
	}
	if code, _ := e.stockReport(admin, "?from=x"); code != 400 {
		t.Fatalf("tanggal buruk: %d", code)
	}
}
