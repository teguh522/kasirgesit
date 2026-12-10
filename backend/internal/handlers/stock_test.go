package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
)

func (e *env) productAPI(method, path, pattern, token string, body any, h func(*Product) http.HandlerFunc) (int, map[string]any) {
	e.t.Helper()
	b, _ := json.Marshal(body)
	mux := http.NewServeMux()
	mux.Handle(pattern, middleware.Chain(h(&Product{DB: e.db}), middleware.Auth(secret), middleware.RequireRole(models.RoleAdmin)))
	req := httptest.NewRequest(method, path, bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func (e *env) restock(token, id string, body any) (int, map[string]any) {
	return e.productAPI("POST", "/api/products/"+id+"/restock", "POST /api/products/{id}/restock", token, body,
		func(p *Product) http.HandlerFunc { return p.Restock })
}

func (e *env) importRows(token string, rows []map[string]any) (int, map[string]any) {
	return e.productAPI("POST", "/api/products/import", "POST /api/products/import", token, map[string]any{"rows": rows},
		func(p *Product) http.HandlerFunc { return p.Import })
}

func TestRestock_AddsStockMovementAndCost(t *testing.T) {
	e := newEnv(t)
	admin := e.token(e.admin, models.RoleAdmin, 1)
	var before models.Product
	e.db.First(&before, "id = ?", e.p1)

	code, out := e.restock(admin, e.p1, map[string]any{"qty": 24, "cost_price": 13000, "note": "Dari supplier A"})
	if code != 200 || int(out["stock"].(float64)) != 34 || int(out["cost_price"].(float64)) != 13000 {
		t.Fatalf("code=%d out=%v", code, out)
	}
	var mv models.StockMovement
	if err := e.db.First(&mv, "reason = ?", "restock").Error; err != nil {
		t.Fatal(err)
	}
	if mv.QtyChange != 24 || mv.Note != "Dari supplier A" || mv.ProductID != e.p1 || mv.RefID != nil {
		t.Fatalf("kartu stok: %+v", mv)
	}
	var after models.Product
	e.db.First(&after, "id = ?", e.p1)
	if !after.UpdatedAt.After(before.UpdatedAt) {
		t.Fatal("updated_at harus naik agar pull sinkron membawa stok")
	}

	// Tanpa cost_price: harga beli tidak berubah.
	e.restock(admin, e.p1, map[string]any{"qty": 1})
	e.db.First(&after, "id = ?", e.p1)
	if after.CostPrice != 13000 || after.Stock != 35 {
		t.Fatalf("stok=%d hpp=%d", after.Stock, after.CostPrice)
	}
}

func TestRestock_RecoversNegativeStock(t *testing.T) {
	e := newEnv(t)
	e.db.Model(&models.Product{}).Where("id = ?", e.p1).Update("stock", -4)
	_, out := e.restock(e.token(e.admin, models.RoleAdmin, 1), e.p1, map[string]any{"qty": 10})
	if int(out["stock"].(float64)) != 6 {
		t.Fatalf("%v", out)
	}
}

func TestRestock_RejectsAndIsolation(t *testing.T) {
	e := newEnv(t)
	admin := e.token(e.admin, models.RoleAdmin, 1)
	for name, body := range map[string]any{
		"qty nol":           map[string]any{"qty": 0},
		"qty minus":         map[string]any{"qty": -3},
		"qty terlalu besar": map[string]any{"qty": maxRestockQty + 1},
		"harga minus":       map[string]any{"qty": 1, "cost_price": -1},
		"catatan panjang":   map[string]any{"qty": 1, "note": strings.Repeat("a", 201)},
	} {
		if code, _ := e.restock(admin, e.p1, body); code != 422 {
			t.Fatalf("%s: %d, want 422", name, code)
		}
	}
	if code, _ := e.restock(admin, e.p1, map[string]any{"qty": 1, "rahasia": 1}); code != 400 {
		t.Fatalf("field asing harus 400, got %d", code)
	}
	// Produk toko lain, produk terhapus, produk tidak ada -> 404; stok tidak berubah.
	for _, id := range []string{e.other, e.deleted, "00000000-0000-4000-8000-000000000000"} {
		if code, _ := e.restock(admin, id, map[string]any{"qty": 5}); code != 404 {
			t.Fatalf("%s: %d, want 404", id, code)
		}
	}
	if e.stock(e.other) != 9 || e.stock(e.deleted) != 3 || e.stock(e.p1) != 10 {
		t.Fatal("stok tidak boleh berubah")
	}
	if e.count(&models.StockMovement{}) != 0 {
		t.Fatal("tidak boleh ada kartu stok")
	}
	if code, _ := e.restock(e.token(e.cashier, models.RoleCashier, 1), e.p1, map[string]any{"qty": 1}); code != 403 {
		t.Fatalf("kasir harus 403, got %d", code)
	}
}

func row(barcode, name string, sell, stock int) map[string]any {
	return map[string]any{"barcode": barcode, "name": name, "category": "Makanan", "unit": "pcs", "cost_price": 1000, "sell_price": sell, "stock": stock, "min_stock": 2}
}

func TestImport_CreatesUpdatesAndKeepsExistingStock(t *testing.T) {
	e := newEnv(t)
	admin := e.token(e.admin, models.RoleAdmin, 1)
	// "111" = Kopi (stok 10) sudah ada; "777" baru.
	code, out := e.importRows(admin, []map[string]any{row("111", "Kopi Baru", 20000, 999), row("777", "Wafer", 5000, 12)})
	if code != 200 || int(out["created"].(float64)) != 1 || int(out["updated"].(float64)) != 1 {
		t.Fatalf("code=%d out=%v", code, out)
	}
	var kopi, wafer models.Product
	e.db.First(&kopi, "id = ?", e.p1)
	e.db.First(&wafer, "barcode = ? AND store_id = 1", "777")
	if kopi.Name != "Kopi Baru" || kopi.SellPrice != 20000 || kopi.Stock != 10 || kopi.MinStock != 2 {
		t.Fatalf("produk lama: %+v (stok harus tetap 10)", kopi)
	}
	if wafer.Stock != 12 || !wafer.Active || wafer.Unit != "pcs" {
		t.Fatalf("produk baru: %+v", wafer)
	}
	// Impor ulang aman: tidak menggandakan produk.
	_, out = e.importRows(admin, []map[string]any{row("777", "Wafer", 5500, 50)})
	if int(out["created"].(float64)) != 0 || int(out["updated"].(float64)) != 1 {
		t.Fatalf("%v", out)
	}
	var n int64
	e.db.Model(&models.Product{}).Where("store_id = 1 AND barcode = ?", "777").Count(&n)
	e.db.First(&wafer, "barcode = ? AND store_id = 1", "777")
	if n != 1 || wafer.Stock != 12 || wafer.SellPrice != 5500 {
		t.Fatalf("n=%d %+v", n, wafer)
	}
}

func TestImport_AllOrNothingWithRowErrors(t *testing.T) {
	e := newEnv(t)
	admin := e.token(e.admin, models.RoleAdmin, 1)
	var before int64
	e.db.Model(&models.Product{}).Count(&before)

	bad := row("889", "Salah", -1, 0)
	dup := row("888", "Kembar", 1000, 1)
	code, out := e.importRows(admin, []map[string]any{row("888", "Baik", 1000, 1), bad, dup, row("", "Tanpa barcode", 1, 1)})
	if code != 422 {
		t.Fatalf("code %d: %v", code, out)
	}
	rows := out["rows"].([]any)
	got := map[int]string{}
	for _, r := range rows {
		m := r.(map[string]any)
		got[int(m["row"].(float64))] = m["error"].(string)
	}
	if len(got) != 3 || !strings.Contains(got[2], "Harga") || !strings.Contains(got[3], "baris 1") || !strings.Contains(got[4], "Barcode") {
		t.Fatalf("galat per baris: %v", got)
	}
	if !strings.Contains(out["error"].(string), "3 baris") {
		t.Fatalf("pesan: %v", out["error"])
	}
	var after int64
	e.db.Model(&models.Product{}).Count(&after)
	if after != before {
		t.Fatal("tidak ada produk yang boleh masuk (baris valid pertama ikut dibatalkan)")
	}
}

func TestImport_LimitsAuthAndIsolation(t *testing.T) {
	e := newEnv(t)
	admin := e.token(e.admin, models.RoleAdmin, 1)
	if code, _ := e.importRows(admin, nil); code != 400 {
		t.Fatalf("kosong: %d", code)
	}
	many := make([]map[string]any, maxImportRows+1)
	if code, _ := e.importRows(admin, many); code != 400 {
		t.Fatalf(">1000: %d", code)
	}
	if code, _ := e.importRows(e.token(e.cashier, models.RoleCashier, 1), []map[string]any{row("1", "x", 1, 1)}); code != 403 {
		t.Fatalf("kasir: %d", code)
	}
	// Barcode "111" juga ada di toko 2 (milik toko lain): impor toko 1 tidak menyentuhnya.
	e.importRows(admin, []map[string]any{row("111", "Ubah", 1, 1)})
	var other models.Product
	e.db.First(&other, "id = ?", e.other)
	if other.Name != "Milik toko lain" {
		t.Fatalf("toko lain berubah: %+v", other)
	}
	// Produk terhapus dengan barcode sama: impor membuat produk baru, bukan menghidupkan yang lama.
	_, out := e.importRows(admin, []map[string]any{row("333", "Baru lagi", 1000, 4)})
	if int(out["created"].(float64)) != 1 {
		t.Fatalf("%v", out)
	}
	// Nilai di luar batas.
	huge := row("900", "Besar", 1, 1)
	huge["stock"] = maxStockValue + 1
	if code, _ := e.importRows(admin, []map[string]any{huge}); code != 422 {
		t.Fatalf("stok terlalu besar: %d", code)
	}
}
