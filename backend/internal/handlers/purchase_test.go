package handlers

import (
	"encoding/json"
	"fmt"
	"sync"
	"testing"

	"kasirgesit/internal/features"
	"kasirgesit/internal/models"
	"kasirgesit/internal/tenancy"
)

type obj = map[string]any

func decode(t *testing.T, b []byte) obj {
	t.Helper()
	var o obj
	if err := json.Unmarshal(b, &o); err != nil {
		t.Fatalf("bukan JSON objek: %s", b)
	}
	return o
}

// poSetup: owner usaha A, satu supplier aktif, dan dua produk (Kopi A sudah ada di tenantEnv, ditambah Teh A).
type poSetup struct {
	e        *tenantEnv
	tok      string
	supplier string
	p1, p2   string
}

func newPOSetup(t *testing.T) *poSetup {
	e := newTenantEnv(t)
	tok := e.tokenFor("usaha-a")
	s := &poSetup{e: e, tok: tok, p1: e.prodA.ID}
	teh := models.Product{StoreID: e.storeA.ID, Barcode: "222", Name: "Teh A", Unit: "box", SellPrice: 5000, Active: true}
	if err := e.db.Create(&teh).Error; err != nil {
		t.Fatal(err)
	}
	s.p2 = teh.ID
	code, body := e.do("POST", "/api/suppliers", tok, obj{"name": "CV Sumber Jaya", "phone": "0812"})
	if code != 201 {
		t.Fatalf("supplier: %d %s", code, body)
	}
	s.supplier = decode(t, body)["id"].(string)
	return s
}

func (s *poSetup) items(qty1 int, cost1 int64, qty2 int, cost2 int64) []obj {
	return []obj{
		{"product_id": s.p1, "qty": qty1, "unit_cost": cost1},
		{"product_id": s.p2, "qty": qty2, "unit_cost": cost2},
	}
}

func (s *poSetup) create(t *testing.T, items []obj) obj {
	t.Helper()
	code, body := s.e.do("POST", "/api/purchase-orders", s.tok, obj{"supplier_id": s.supplier, "note": "uji", "items": items})
	if code != 201 {
		t.Fatalf("buat PO: %d %s", code, body)
	}
	return decode(t, body)
}

func (s *poSetup) act(id, action string, body any) (int, obj) {
	code, b := s.e.do("POST", "/api/purchase-orders/"+id+"/"+action, s.tok, body)
	var o obj
	_ = json.Unmarshal(b, &o)
	return code, o
}

func (s *poSetup) stock(t *testing.T, productID string) (stock int, cost int64) {
	t.Helper()
	var p models.Product
	if err := s.e.db.Unscoped().First(&p, "id = ?", productID).Error; err != nil {
		t.Fatal(err)
	}
	return p.Stock, p.CostPrice
}

func itemID(po obj, idx int) string { return po["items"].([]any)[idx].(map[string]any)["id"].(string) }

func TestPurchasing_SupplierRules(t *testing.T) {
	s := newPOSetup(t)
	e := s.e
	if c, _ := e.do("POST", "/api/suppliers", s.tok, obj{"name": "  cv sumber JAYA "}); c != 409 {
		t.Fatalf("nama kembar (tak peka huruf) harus 409, got %d", c)
	}
	for _, body := range []obj{{"name": ""}, {"name": "   "}, {"name": string(make([]rune, 101))}, {"name": "A", "phone": fmt.Sprint(make([]byte, 40))}} {
		if c, _ := e.do("POST", "/api/suppliers", s.tok, body); c != 422 {
			t.Fatalf("validasi %v: %d, want 422", body, c)
		}
	}
	if c, _ := e.do("POST", "/api/suppliers", s.tok, obj{"name": "X", "bukan_field": 1}); c != 400 {
		t.Fatalf("field tak dikenal harus 400, got %d", c)
	}
	// supplier nonaktif disimpan apa adanya dan bisa disaring
	c, b := e.do("POST", "/api/suppliers", s.tok, obj{"name": "Toko Lama", "active": false})
	if c != 201 || decode(t, b)["active"] != false {
		t.Fatalf("nonaktif: %d %s", c, b)
	}
	old := decode(t, b)["id"].(string)
	_, b = e.do("GET", "/api/suppliers?active=false", s.tok, nil)
	var list []obj
	_ = json.Unmarshal(b, &list)
	if len(list) != 1 || list[0]["name"] != "Toko Lama" {
		t.Fatalf("filter active=false: %s", b)
	}
	_, b = e.do("GET", "/api/suppliers?q=sumber", s.tok, nil)
	_ = json.Unmarshal(b, &list)
	if len(list) != 1 || list[0]["name"] != "CV Sumber Jaya" {
		t.Fatalf("cari: %s", b)
	}
	// supplier nonaktif tidak bisa dipakai di PO baru
	code, body := e.do("POST", "/api/purchase-orders", s.tok, obj{"supplier_id": old, "items": s.items(1, 100, 1, 100)})
	if code != 422 {
		t.Fatalf("supplier nonaktif: %d %s", code, body)
	}
	// ubah: nama bentrok 409, ubah sah 200
	if c, _ := e.do("PUT", "/api/suppliers/"+old, s.tok, obj{"name": "cv sumber jaya"}); c != 409 {
		t.Fatalf("ubah ke nama kembar: %d", c)
	}
	if c, b := e.do("PUT", "/api/suppliers/"+old, s.tok, obj{"name": "Toko Baru", "address": "Jl. Mawar"}); c != 200 || decode(t, b)["active"] != true {
		t.Fatalf("ubah: %d %s", c, b)
	}
	// hapus ditolak bila ada PO terbuka; boleh bila PO selesai/batal; PO lama tetap menampilkan nama
	po := s.create(t, s.items(1, 1000, 1, 2000))
	if c, _ := e.do("DELETE", "/api/suppliers/"+s.supplier, s.tok, nil); c != 409 {
		t.Fatalf("hapus dengan PO terbuka harus 409, got %d", c)
	}
	if c, _ := s.act(po["id"].(string), "cancel", nil); c != 200 {
		t.Fatalf("batal: %d", c)
	}
	if c, _ := e.do("DELETE", "/api/suppliers/"+s.supplier, s.tok, nil); c != 204 {
		t.Fatalf("hapus: %d", c)
	}
	_, b = e.do("GET", "/api/suppliers", s.tok, nil)
	_ = json.Unmarshal(b, &list)
	if len(list) != 1 {
		t.Fatalf("supplier terhapus masih muncul: %s", b)
	}
	_, b = e.do("GET", "/api/purchase-orders/"+po["id"].(string), s.tok, nil)
	if decode(t, b)["supplier_name"] != "CV Sumber Jaya" {
		t.Fatalf("nama supplier terhapus hilang dari PO lama: %s", b)
	}
	if c, _ := e.do("PUT", "/api/suppliers/not-a-uuid", s.tok, obj{"name": "Z"}); c != 404 {
		t.Fatalf("id bukan uuid: %d", c)
	}
}

func TestPurchasing_FullFlowReceiveStockAndCost(t *testing.T) {
	s := newPOSetup(t)
	e := s.e
	po := s.create(t, s.items(5, 3000, 2, 20000))
	id := po["id"].(string)
	if po["status"] != "draft" || num(po, "total") != 5*3000+2*20000 || po["number"] == "" || po["created_by"] != "Owner usaha-a" {
		t.Fatalf("draf: %v", po)
	}
	// penomoran urut per hari
	po2 := s.create(t, s.items(1, 100, 1, 100))
	n1, n2 := po["number"].(string), po2["number"].(string)
	if n1[len(n1)-4:] != "0001" || n2[len(n2)-4:] != "0002" || n1[:len(n1)-4] != n2[:len(n2)-4] {
		t.Fatalf("nomor PO: %s %s", n1, n2)
	}
	// ubah draf mengganti seluruh baris dan total
	code, body := e.do("PUT", "/api/purchase-orders/"+id, s.tok, obj{"supplier_id": s.supplier, "expected_date": "2026-12-20", "note": "revisi",
		"items": s.items(10, 3000, 4, 20000)})
	po = decode(t, body)
	if code != 200 || num(po, "total") != 110000 || po["expected_date"] != "2026-12-20" || len(po["items"].([]any)) != 2 {
		t.Fatalf("ubah draf: %d %s", code, body)
	}
	// terima sebelum dipesan ditolak
	if c, _ := s.act(id, "receive", obj{"items": []obj{{"item_id": itemID(po, 0), "qty": 1}}}); c != 409 {
		t.Fatalf("terima saat draft: %d", c)
	}
	if c, o := s.act(id, "order", nil); c != 200 || o["status"] != "ordered" || o["ordered_at"] == nil {
		t.Fatalf("pesan: %d %v", c, o)
	}
	if c, _ := e.do("PUT", "/api/purchase-orders/"+id, s.tok, obj{"supplier_id": s.supplier, "items": s.items(1, 1, 1, 1)}); c != 409 {
		t.Fatalf("ubah setelah dipesan harus 409, got %d", c)
	}
	// items diurut menurut nama: Kopi A, Teh A
	kopi, teh := itemID(po, 0), itemID(po, 1)

	// terima sebagian: Kopi 6 dari 10
	c, o := s.act(id, "receive", obj{"items": []obj{{"item_id": kopi, "qty": 6}}, "note": "kiriman 1"})
	if c != 200 || o["status"] != "partial" || num(o, "qty_received") != 6 {
		t.Fatalf("terima sebagian: %d %v", c, o)
	}
	if st, cost := s.stock(t, s.p1); st != 6 || cost != 3000 {
		t.Fatalf("stok/harga beli Kopi: %d %d", st, cost)
	}
	var mv models.StockMovement
	if err := e.db.Where("product_id = ? AND ref_id = ?", s.p1, id).First(&mv).Error; err != nil {
		t.Fatalf("kartu stok: %v", err)
	}
	if mv.QtyChange != 6 || mv.Reason != models.ReasonRestock || mv.Note != "PO "+n1+": kiriman 1" {
		t.Fatalf("movement: %+v", mv)
	}
	// melebihi sisa ditolak dan tidak mengubah apa pun
	c, o = s.act(id, "receive", obj{"items": []obj{{"item_id": kopi, "qty": 5}, {"item_id": teh, "qty": 1}}})
	if c != 422 {
		t.Fatalf("melebihi sisa: %d %v", c, o)
	}
	if st, _ := s.stock(t, s.p2); st != 0 {
		t.Fatalf("penerimaan gagal harus atomik, stok Teh %d", st)
	}
	// item bukan milik PO, qty 0, item kembar
	for _, bad := range []obj{
		{"items": []obj{{"item_id": "00000000-0000-0000-0000-000000000000", "qty": 1}}},
		{"items": []obj{{"item_id": kopi, "qty": 0}}},
		{"items": []obj{{"item_id": kopi, "qty": 1}, {"item_id": kopi, "qty": 1}}},
		{"items": []obj{}},
	} {
		if c, _ := s.act(id, "receive", bad); c != 422 {
			t.Fatalf("validasi terima %v: %d", bad, c)
		}
	}
	// batal ditolak setelah ada barang diterima
	if c, _ := s.act(id, "cancel", nil); c != 409 {
		t.Fatalf("batal saat partial: %d", c)
	}
	// terima sisa -> received
	c, o = s.act(id, "receive", obj{"items": []obj{{"item_id": kopi, "qty": 4}, {"item_id": teh, "qty": 4}}})
	if c != 200 || o["status"] != "received" || o["completed_at"] == nil || num(o, "qty_received") != 14 {
		t.Fatalf("terima sisa: %d %v", c, o)
	}
	if st, cost := s.stock(t, s.p2); st != 4 || cost != 20000 {
		t.Fatalf("stok/harga beli Teh: %d %d", st, cost)
	}
	if c, _ := s.act(id, "receive", obj{"items": []obj{{"item_id": teh, "qty": 1}}}); c != 409 {
		t.Fatalf("terima setelah selesai: %d", c)
	}
	if c, _ := s.act(id, "close", nil); c != 409 {
		t.Fatalf("close setelah selesai: %d", c)
	}
}

func TestPurchasing_CloseShortAndCancelAndList(t *testing.T) {
	s := newPOSetup(t)
	e := s.e
	a := s.create(t, s.items(5, 1000, 5, 1000))
	aid := a["id"].(string)
	s.act(aid, "order", nil)
	if c, o := s.act(aid, "close", nil); c != 409 {
		t.Fatalf("close dari ordered harus 409: %d %v", c, o)
	}
	s.act(aid, "receive", obj{"items": []obj{{"item_id": itemID(a, 0), "qty": 2}}})
	c, o := s.act(aid, "close", nil)
	if c != 200 || o["status"] != "received" || num(o, "qty_received") != 2 || num(o, "qty_ordered") != 10 {
		t.Fatalf("close: %d %v", c, o)
	}
	if st, _ := s.stock(t, s.p1); st != 2 {
		t.Fatalf("close tidak boleh mengubah stok: %d", st)
	}

	b := s.create(t, s.items(1, 1, 1, 1))
	bid := b["id"].(string)
	if c, o := s.act(bid, "cancel", nil); c != 200 || o["status"] != "cancelled" || o["completed_at"] == nil {
		t.Fatalf("batal: %d %v", c, o)
	}
	if c, _ := s.act(bid, "order", nil); c != 409 {
		t.Fatalf("pesan setelah batal: %d", c)
	}

	list := func(q string) []obj {
		_, body := e.do("GET", "/api/purchase-orders"+q, s.tok, nil)
		var out []obj
		_ = json.Unmarshal(body, &out)
		return out
	}
	if l := list(""); len(l) != 2 || num(l[0], "item_count") != 2 {
		t.Fatalf("daftar: %v", l)
	}
	if l := list("?status=cancelled"); len(l) != 1 || l[0]["id"] != bid {
		t.Fatalf("filter status: %v", l)
	}
	if l := list("?q=sumber"); len(l) != 2 {
		t.Fatalf("cari nama supplier: %v", l)
	}
	if l := list("?q=" + a["number"].(string)); len(l) != 1 || l[0]["id"] != aid {
		t.Fatalf("cari nomor: %v", l)
	}
	if l := list("?supplier_id=" + s.supplier); len(l) != 2 {
		t.Fatalf("filter supplier: %v", l)
	}
	if c, _ := e.do("GET", "/api/purchase-orders?supplier_id=x", s.tok, nil); c != 400 {
		t.Fatalf("filter supplier tidak valid: %d", c)
	}
}

func TestPurchasing_Validation(t *testing.T) {
	s := newPOSetup(t)
	e := s.e
	ok := func() obj { return obj{"supplier_id": s.supplier, "items": s.items(1, 100, 1, 100)} }
	cases := map[string]func(o obj){
		"tanpa supplier": func(o obj) { delete(o, "supplier_id") },
		"tanpa barang":   func(o obj) { o["items"] = []obj{} },
		"produk kembar": func(o obj) {
			o["items"] = []obj{{"product_id": s.p1, "qty": 1, "unit_cost": 1}, {"product_id": s.p1, "qty": 2, "unit_cost": 1}}
		},
		"qty nol":             func(o obj) { o["items"] = []obj{{"product_id": s.p1, "qty": 0, "unit_cost": 1}} },
		"qty terlalu besar":   func(o obj) { o["items"] = []obj{{"product_id": s.p1, "qty": 1_000_001, "unit_cost": 1}} },
		"tanpa unit_cost":     func(o obj) { o["items"] = []obj{{"product_id": s.p1, "qty": 1}} },
		"harga minus":         func(o obj) { o["items"] = []obj{{"product_id": s.p1, "qty": 1, "unit_cost": -1}} },
		"harga terlalu besar": func(o obj) { o["items"] = []obj{{"product_id": s.p1, "qty": 1, "unit_cost": 1_000_000_001}} },
		"tanggal buruk":       func(o obj) { o["expected_date"] = "20-12-2026" },
		"tanggal mustahil":    func(o obj) { o["expected_date"] = "2026-02-30" },
		"produk tak ada": func(o obj) {
			o["items"] = []obj{{"product_id": "00000000-0000-0000-0000-000000000000", "qty": 1, "unit_cost": 1}}
		},
		"catatan panjang": func(o obj) { o["note"] = string(make([]rune, 201)) },
	}
	for name, mut := range cases {
		o := ok()
		mut(o)
		if c, body := e.do("POST", "/api/purchase-orders", s.tok, o); c != 422 {
			t.Errorf("%s: %d %s, want 422", name, c, body)
		}
	}
	// tanggal kosong boleh; supplier tak dikenal 404
	o := ok()
	o["expected_date"] = ""
	if c, _ := e.do("POST", "/api/purchase-orders", s.tok, o); c != 201 {
		t.Fatalf("tanggal kosong: %d", c)
	}
	o = ok()
	o["supplier_id"] = "00000000-0000-0000-0000-000000000000"
	if c, _ := e.do("POST", "/api/purchase-orders", s.tok, o); c != 404 {
		t.Fatalf("supplier tak ada: %d", c)
	}
}

func TestPurchasing_TenantIsolationAndFeatureGate(t *testing.T) {
	s := newPOSetup(t)
	e := s.e
	po := s.create(t, s.items(2, 100, 2, 100))
	id := po["id"].(string)
	tokB := e.tokenFor("usaha-b")
	for _, c := range []struct{ method, path string }{
		{"GET", "/api/purchase-orders/" + id}, {"POST", "/api/purchase-orders/" + id + "/order"},
		{"POST", "/api/purchase-orders/" + id + "/cancel"}, {"DELETE", "/api/suppliers/" + s.supplier},
	} {
		if code, _ := e.do(c.method, c.path, tokB, nil); code != 404 {
			t.Errorf("%s %s lintas tenant: %d, want 404", c.method, c.path, code)
		}
	}
	if _, b := e.do("GET", "/api/purchase-orders", tokB, nil); string(b) != "[]\n" {
		t.Fatalf("daftar B bocor: %s", b)
	}
	if _, b := e.do("GET", "/api/suppliers", tokB, nil); string(b) != "[]\n" {
		t.Fatalf("supplier B bocor: %s", b)
	}
	// tenant B tidak boleh memakai supplier atau produk milik A
	if c, _ := e.do("POST", "/api/purchase-orders", tokB, obj{"supplier_id": s.supplier, "items": s.items(1, 1, 1, 1)}); c != 404 {
		t.Fatalf("supplier tenant lain: %d", c)
	}
	_, b := e.do("POST", "/api/suppliers", tokB, obj{"name": "Milik B"})
	supB := decode(t, b)["id"].(string)
	if c, _ := e.do("POST", "/api/purchase-orders", tokB, obj{"supplier_id": supB, "items": []obj{{"product_id": s.p1, "qty": 1, "unit_cost": 1}}}); c != 422 {
		t.Fatalf("produk tenant lain: %d", c)
	}
	// modul dimatikan -> 403 di semua jalur pembelian
	if err := tenancy.SetFeatures(e.db, e.tenA.ID, []string{features.ReportsStock}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/api/suppliers", "/api/purchase-orders", "/api/purchase-orders/" + id} {
		if c, _ := e.do("GET", p, s.tok, nil); c != 403 {
			t.Errorf("%s dengan modul mati: %d, want 403", p, c)
		}
	}
	if c, _ := e.do("GET", "/api/suppliers", tokB, nil); c != 200 {
		t.Fatalf("tenant B tak terpengaruh: %d", c)
	}
}

func TestPurchasing_DoubleReceiveIsSafe(t *testing.T) {
	s := newPOSetup(t)
	po := s.create(t, s.items(5, 1000, 1, 1000))
	id := po["id"].(string)
	s.act(id, "order", nil)
	kopi := itemID(po, 0)
	var wg sync.WaitGroup
	codes := make([]int, 6)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i], _ = s.act(id, "receive", obj{"items": []obj{{"item_id": kopi, "qty": 5}}})
		}()
	}
	wg.Wait()
	okN := 0
	for _, c := range codes {
		if c == 200 {
			okN++
		}
	}
	if st, _ := s.stock(t, s.p1); okN != 1 || st != 5 {
		t.Fatalf("hanya satu penerimaan boleh berhasil: kode %v, stok %d", codes, st)
	}
}

func TestPurchasing_ReceiveDeletedProductStillWorks(t *testing.T) {
	s := newPOSetup(t)
	po := s.create(t, s.items(3, 500, 1, 500))
	id := po["id"].(string)
	s.act(id, "order", nil)
	if err := s.e.db.Delete(&models.Product{}, "id = ?", s.p1).Error; err != nil {
		t.Fatal(err)
	}
	c, o := s.act(id, "receive", obj{"items": []obj{{"item_id": itemID(po, 0), "qty": 3}}})
	if c != 200 {
		t.Fatalf("terima produk terhapus: %d %v", c, o)
	}
	if st, cost := s.stock(t, s.p1); st != 3 || cost != 500 {
		t.Fatalf("stok produk terhapus: %d %d", st, cost)
	}
}
