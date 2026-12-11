package handlers

import (
	"encoding/json"
	"sync"
	"testing"

	"kasirgesit/internal/features"
	"kasirgesit/internal/models"
	"kasirgesit/internal/tenancy"
)

// opSetup: owner usaha A dengan dua produk: Kopi A (stok 10, harga beli 700) dan Teh A (stok 5, harga beli 300).
type opSetup struct {
	e      *tenantEnv
	tok    string
	p1, p2 string
}

func newOpSetup(t *testing.T) *opSetup {
	e := newTenantEnv(t)
	s := &opSetup{e: e, tok: e.tokenFor("usaha-a"), p1: e.prodA.ID}
	if err := e.db.Model(&models.Product{}).Where("id = ?", s.p1).Updates(map[string]any{"stock": 10, "cost_price": 700}).Error; err != nil {
		t.Fatal(err)
	}
	teh := models.Product{StoreID: e.storeA.ID, Barcode: "222", Name: "Teh A", Unit: "box", CostPrice: 300, SellPrice: 5000, Stock: 5, Active: true}
	if err := e.db.Create(&teh).Error; err != nil {
		t.Fatal(err)
	}
	s.p2 = teh.ID
	return s
}

func (s *opSetup) start(t *testing.T) obj {
	t.Helper()
	code, body := s.e.do("POST", "/api/stock-opnames", s.tok, obj{"note": "rak depan"})
	if code != 201 {
		t.Fatalf("buat opname: %d %s", code, body)
	}
	return decode(t, body)
}

func (s *opSetup) count(id string, lines ...obj) (int, obj) {
	code, b := s.e.do("PUT", "/api/stock-opnames/"+id+"/items", s.tok, obj{"lines": lines})
	var o obj
	_ = json.Unmarshal(b, &o)
	return code, o
}

func (s *opSetup) act(id, action string) (int, obj) {
	code, b := s.e.do("POST", "/api/stock-opnames/"+id+"/"+action, s.tok, nil)
	var o obj
	_ = json.Unmarshal(b, &o)
	return code, o
}

func (s *opSetup) stock(t *testing.T, id string) int {
	t.Helper()
	var p models.Product
	if err := s.e.db.Unscoped().First(&p, "id = ?", id).Error; err != nil {
		t.Fatal(err)
	}
	return p.Stock
}

func line(pid string, qty int) obj { return obj{"product_id": pid, "counted_qty": qty} }

func TestOpname_OneDraftPerStoreAndNumber(t *testing.T) {
	s := newOpSetup(t)
	o := s.start(t)
	if o["status"] != "draft" || o["number"] == "" || o["note"] != "rak depan" {
		t.Fatalf("opname baru: %v", o)
	}
	if c, _ := s.e.do("POST", "/api/stock-opnames", s.tok, obj{}); c != 409 {
		t.Fatalf("draf kedua harus 409, got %d", c)
	}
	// setelah dibatalkan, boleh membuat lagi dan nomor naik
	if c, _ := s.act(o["id"].(string), "cancel"); c != 200 {
		t.Fatalf("batal: %d", c)
	}
	o2 := s.start(t)
	if o2["number"] == o["number"] {
		t.Fatalf("nomor harus berbeda: %v", o2["number"])
	}
	if c, _ := s.e.do("POST", "/api/stock-opnames", s.tok, obj{"note": string(make([]rune, 201))}); c != 409 && c != 422 {
		t.Fatalf("catatan terlalu panjang: %d", c)
	}
}

func TestOpname_CountAndCompleteAdjustsStock(t *testing.T) {
	s := newOpSetup(t)
	id := s.start(t)["id"].(string)

	// Kopi: sistem 10, fisik 8 (kurang 2). Teh: sistem 5, fisik 5 (sesuai).
	code, d := s.count(id, line(s.p1, 8), line(s.p2, 5))
	if code != 200 || d["item_count"].(float64) != 2 || d["diff_qty"].(float64) != -2 || d["diff_value"].(float64) != -1400 ||
		d["short_count"].(float64) != 1 || d["over_count"].(float64) != 0 {
		t.Fatalf("ringkasan: %d %v", code, d)
	}
	// hitung ulang Kopi (upsert): fisik 12 (lebih 2)
	code, d = s.count(id, line(s.p1, 12))
	if code != 200 || d["item_count"].(float64) != 2 || d["diff_qty"].(float64) != 2 || d["over_count"].(float64) != 1 {
		t.Fatalf("upsert: %d %v", code, d)
	}
	// sebelum selesai, stok belum berubah
	if st := s.stock(t, s.p1); st != 10 {
		t.Fatalf("stok berubah sebelum selesai: %d", st)
	}
	code, d = s.act(id, "complete")
	if code != 200 || d["status"] != "completed" || d["completed_by"] != "Owner usaha-a" || d["completed_at"] == nil {
		t.Fatalf("selesai: %d %v", code, d)
	}
	if st := s.stock(t, s.p1); st != 12 {
		t.Fatalf("stok Kopi = %d, want 12", st)
	}
	if st := s.stock(t, s.p2); st != 5 {
		t.Fatalf("stok Teh = %d, want 5", st)
	}
	// hanya baris selisih yang masuk kartu stok
	var mv []models.StockMovement
	s.e.db.Where("reason = ?", models.ReasonAdjustment).Find(&mv)
	if len(mv) != 1 || mv[0].ProductID != s.p1 || mv[0].QtyChange != 2 || mv[0].RefID == nil || *mv[0].RefID != id || mv[0].Note != d["number"] {
		t.Fatalf("pergerakan: %+v", mv)
	}
	// terkunci setelah selesai
	if c, _ := s.act(id, "complete"); c != 409 {
		t.Fatalf("selesai dua kali: %d", c)
	}
	if c, _ := s.act(id, "cancel"); c != 409 {
		t.Fatalf("batal setelah selesai: %d", c)
	}
	if c, _ := s.count(id, line(s.p1, 1)); c != 409 {
		t.Fatalf("ubah setelah selesai: %d", c)
	}
	// laporan stok memuat penyesuaian
	_, b := s.e.do("GET", "/api/reports/stock", s.tok, nil)
	var rep struct {
		Items []struct {
			ProductID string `json:"product_id"`
			Adj       int64  `json:"adjustment_qty"`
		}
	}
	_ = json.Unmarshal(b, &rep)
	got := map[string]int64{}
	for _, it := range rep.Items {
		got[it.ProductID] = it.Adj
	}
	if got[s.p1] != 2 || got[s.p2] != 0 {
		t.Fatalf("adjustment_qty: %v", got)
	}
}

func TestOpname_SalesAfterCountAreKept(t *testing.T) {
	s := newOpSetup(t)
	id := s.start(t)["id"].(string)
	s.count(id, line(s.p1, 8)) // snapshot sistem = 10, fisik 8 -> delta -2
	// penjualan 3 pcs tiba di server sesudah dihitung
	if err := s.e.db.Model(&models.Product{}).Where("id = ?", s.p1).Update("stock", 7).Error; err != nil {
		t.Fatal(err)
	}
	if c, _ := s.act(id, "complete"); c != 200 {
		t.Fatalf("selesai: %d", c)
	}
	// stock + delta = 7 - 2 = 5 (bukan 8): penjualan yang tiba setelah hitung tidak hilang
	if st := s.stock(t, s.p1); st != 5 {
		t.Fatalf("stok = %d, want 5", st)
	}
}

func TestOpname_SnapshotRefreshedOnRecount(t *testing.T) {
	s := newOpSetup(t)
	id := s.start(t)["id"].(string)
	s.count(id, line(s.p1, 10))
	s.e.db.Model(&models.Product{}).Where("id = ?", s.p1).Update("stock", 6)
	_, d := s.count(id, line(s.p1, 6)) // hitung ulang: snapshot diambil lagi
	it := d["items"].([]any)[0].(map[string]any)
	if it["system_qty"].(float64) != 6 || it["diff_qty"].(float64) != 0 {
		t.Fatalf("snapshot: %v", it)
	}
	if c, _ := s.act(id, "complete"); c != 200 {
		t.Fatal(c)
	}
	var n int64
	s.e.db.Model(&models.StockMovement{}).Where("reason = ?", models.ReasonAdjustment).Count(&n)
	if n != 0 || s.stock(t, s.p1) != 6 {
		t.Fatalf("selisih 0 tidak boleh menulis pergerakan: n=%d", n)
	}
}

func TestOpname_ValidationAndDeleteItem(t *testing.T) {
	s := newOpSetup(t)
	id := s.start(t)["id"].(string)
	if c, _ := s.act(id, "complete"); c != 422 {
		t.Fatalf("selesai tanpa baris: %d, want 422", c)
	}
	for name, lines := range map[string][]obj{
		"kosong":        {},
		"negatif":       {line(s.p1, -1)},
		"terlalu besar": {line(s.p1, 1_000_001)},
		"kembar":        {line(s.p1, 1), line(s.p1, 2)},
		"bukan uuid":    {line("abc", 1)},
		"tanpa jumlah":  {obj{"product_id": s.p1}},
	} {
		if c, _ := s.count(id, lines...); c != 422 {
			t.Errorf("%s: %d, want 422", name, c)
		}
	}
	if c, _ := s.count(id, line("00000000-0000-4000-8000-000000000000", 1)); c != 404 {
		t.Errorf("produk tak ada: %d, want 404", c)
	}
	if c, _ := s.e.do("PUT", "/api/stock-opnames/"+id+"/items", s.tok, obj{"lines": []obj{line(s.p1, 1)}, "x": 1}); c != 400 {
		t.Errorf("field tak dikenal: %d, want 400", c)
	}
	s.count(id, line(s.p1, 1), line(s.p2, 1))
	if c, _ := s.e.do("DELETE", "/api/stock-opnames/"+id+"/items/"+s.p2, s.tok, nil); c != 204 {
		t.Fatalf("hapus baris: %d", c)
	}
	if c, _ := s.e.do("DELETE", "/api/stock-opnames/"+id+"/items/"+s.p2, s.tok, nil); c != 404 {
		t.Fatalf("hapus baris lagi: %d, want 404", c)
	}
	s.act(id, "complete")
	// Teh tidak dihitung -> tidak berubah
	if st := s.stock(t, s.p2); st != 5 {
		t.Fatalf("Teh berubah padahal tidak dihitung: %d", st)
	}
	if c, _ := s.e.do("DELETE", "/api/stock-opnames/"+id+"/items/"+s.p1, s.tok, nil); c != 409 {
		t.Fatalf("hapus baris setelah selesai: %d, want 409", c)
	}
	// daftar dan filter
	_, b := s.e.do("GET", "/api/stock-opnames?status=completed", s.tok, nil)
	var list []obj
	_ = json.Unmarshal(b, &list)
	if len(list) != 1 || list[0]["status"] != "completed" {
		t.Fatalf("daftar: %s", b)
	}
	if c, _ := s.e.do("GET", "/api/stock-opnames?status=ngawur", s.tok, nil); c != 400 {
		t.Fatalf("filter status salah: %d", c)
	}
}

func TestOpname_DeletedProductStillAdjusted(t *testing.T) {
	s := newOpSetup(t)
	id := s.start(t)["id"].(string)
	s.count(id, line(s.p2, 2))
	if err := s.e.db.Delete(&models.Product{}, "id = ?", s.p2).Error; err != nil {
		t.Fatal(err)
	}
	if c, _ := s.act(id, "complete"); c != 200 {
		t.Fatalf("selesai: %d", c)
	}
	if st := s.stock(t, s.p2); st != 2 {
		t.Fatalf("stok = %d, want 2", st)
	}
	// produk yang sudah dihapus tidak bisa dihitung di opname baru
	id2 := s.start(t)["id"].(string)
	if c, _ := s.count(id2, line(s.p2, 1)); c != 404 {
		t.Fatalf("hitung produk terhapus: %d, want 404", c)
	}
}

func TestOpname_TenantIsolationAndFeatureGate(t *testing.T) {
	s := newOpSetup(t)
	e := s.e
	id := s.start(t)["id"].(string)
	s.count(id, line(s.p1, 1))
	tokB := e.tokenFor("usaha-b")
	for _, c := range []struct{ method, path string }{
		{"GET", "/api/stock-opnames/" + id}, {"POST", "/api/stock-opnames/" + id + "/complete"},
		{"POST", "/api/stock-opnames/" + id + "/cancel"}, {"PUT", "/api/stock-opnames/" + id + "/items"},
		{"DELETE", "/api/stock-opnames/" + id + "/items/" + s.p1},
	} {
		var body any
		if c.method == "PUT" {
			body = obj{"lines": []obj{line(e.prodB.ID, 1)}}
		}
		if code, _ := e.do(c.method, c.path, tokB, body); code != 404 {
			t.Errorf("%s %s lintas tenant: %d, want 404", c.method, c.path, code)
		}
	}
	if _, b := e.do("GET", "/api/stock-opnames", tokB, nil); string(b) != "[]\n" {
		t.Fatalf("daftar B bocor: %s", b)
	}
	// tenant B punya draf sendiri walau A punya draf; produk A tidak bisa dihitung oleh B
	idB := decode(t, mustDo(t, e, "POST", "/api/stock-opnames", tokB, obj{}))["id"].(string)
	if c, _ := e.do("PUT", "/api/stock-opnames/"+idB+"/items", tokB, obj{"lines": []obj{line(s.p1, 1)}}); c != 404 {
		t.Fatalf("produk tenant lain: %d, want 404", c)
	}
	if st := s.stock(t, s.p1); st != 10 {
		t.Fatalf("stok A berubah: %d", st)
	}
	// modul dimatikan -> 403
	if err := tenancy.SetFeatures(e.db, e.tenA.ID, []string{features.ReportsStock}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/api/stock-opnames", "/api/stock-opnames/" + id} {
		if c, _ := e.do("GET", p, s.tok, nil); c != 403 {
			t.Errorf("%s dengan modul mati: %d, want 403", p, c)
		}
	}
	if c, _ := e.do("GET", "/api/stock-opnames", tokB, nil); c != 200 {
		t.Fatalf("tenant B tak terpengaruh: %d", c)
	}
	if c, _ := e.do("GET", "/api/stock-opnames", "", nil); c != 401 {
		t.Fatalf("tanpa token: %d, want 401", c)
	}
}

func mustDo(t *testing.T, e *tenantEnv, method, path, tok string, body any) []byte {
	t.Helper()
	c, b := e.do(method, path, tok, body)
	if c >= 300 {
		t.Fatalf("%s %s: %d %s", method, path, c, b)
	}
	return b
}

func TestOpname_ConcurrentCompleteAppliesOnce(t *testing.T) {
	s := newOpSetup(t)
	id := s.start(t)["id"].(string)
	s.count(id, line(s.p1, 4)) // delta -6
	var wg sync.WaitGroup
	codes := make([]int, 6)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i], _ = s.act(id, "complete")
		}()
	}
	wg.Wait()
	ok := 0
	for _, c := range codes {
		if c == 200 {
			ok++
		}
	}
	if st := s.stock(t, s.p1); ok != 1 || st != 4 {
		t.Fatalf("ok=%d stok=%d (codes %v), want satu sukses dan stok 4", ok, st, codes)
	}
	var n int64
	s.e.db.Model(&models.StockMovement{}).Where("reason = ?", models.ReasonAdjustment).Count(&n)
	if n != 1 {
		t.Fatalf("pergerakan = %d, want 1", n)
	}
}

func TestOpname_ConcurrentCreateOnlyOneDraft(t *testing.T) {
	s := newOpSetup(t)
	var wg sync.WaitGroup
	codes := make([]int, 6)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i], _ = s.e.do("POST", "/api/stock-opnames", s.tok, obj{})
		}()
	}
	wg.Wait()
	created := 0
	for _, c := range codes {
		if c == 201 {
			created++
		}
	}
	var n int64
	s.e.db.Model(&models.StockOpname{}).Where("status = ?", models.OpnameDraft).Count(&n)
	if created != 1 || n != 1 {
		t.Fatalf("dibuat=%d draf=%d (codes %v), want 1 dan 1", created, n, codes)
	}
}
