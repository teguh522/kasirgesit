package handlers

import (
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"kasirgesit/internal/features"
	"kasirgesit/internal/models"
	"kasirgesit/internal/tenancy"
)

func TestReturns_NetAmountsAndRefundFor(t *testing.T) {
	items := []models.SaleItem{{ID: "a", LineTotal: 9000}, {ID: "b", LineTotal: 2000}}
	net := netAmounts(items, 500)
	if net["a"] != 8591 || net["b"] != 1909 || net["a"]+net["b"] != 10500 {
		t.Fatalf("net = %v", net)
	}
	// tiga baris, diskon hampir penuh: tidak boleh ada net negatif dan jumlah = total
	three := []models.SaleItem{{ID: "1", LineTotal: 4}, {ID: "2", LineTotal: 3}, {ID: "3", LineTotal: 3}}
	n3 := netAmounts(three, 9)
	if n3["1"] < 0 || n3["2"] < 0 || n3["3"] < 0 || n3["1"]+n3["2"]+n3["3"] != 1 {
		t.Fatalf("net tiga baris = %v", n3)
	}
	// diskon 100%
	if z := netAmounts(three, 10); z["1"]+z["2"]+z["3"] != 0 {
		t.Fatalf("diskon penuh = %v", z)
	}
	// tanpa diskon
	if n := netAmounts(items, 0); n["a"] != 9000 || n["b"] != 2000 {
		t.Fatalf("tanpa diskon = %v", n)
	}
	// kumulatif: berapa pun cara memecah, jumlahnya tepat net
	for _, split := range [][]int{{1, 1, 1}, {2, 1}, {3}, {1, 2}} {
		var sum int64
		p := 0
		for _, q := range split {
			sum += refundFor(8591, 3, p, q)
			p += q
		}
		if sum != 8591 {
			t.Fatalf("pecahan %v = %d, want 8591", split, sum)
		}
	}
}

// retSetup: owner usaha A dengan satu struk: Kopi A 3 x 3000 dan Teh A 2 x 1000, diskon transaksi 500 (total 10500).
type retSetup struct {
	e            *tenantEnv
	tok          string
	p1, p2       string
	sale         models.Sale
	itemA, itemB string
	shift        string
}

func newRetSetup(t *testing.T, method string) *retSetup {
	e := newTenantEnv(t)
	s := &retSetup{e: e, tok: e.tokenFor("usaha-a"), p1: e.prodA.ID}
	e.db.Model(&models.Product{}).Where("id = ?", s.p1).Updates(map[string]any{"stock": 10, "cost_price": 2000})
	teh := models.Product{StoreID: e.storeA.ID, Barcode: "222", Name: "Teh A", Unit: "box", CostPrice: 600, SellPrice: 1000, Stock: 10, Active: true}
	if err := e.db.Create(&teh).Error; err != nil {
		t.Fatal(err)
	}
	s.p2 = teh.ID
	s.shift = uuid.NewString()
	if err := e.db.Create(&models.Shift{ID: s.shift, StoreID: e.storeA.ID, DeviceID: "D1", CashierID: e.ownerA.ID, OpenedAt: time.Now().Add(-time.Hour), OpeningCash: 100000, SyncedBy: e.ownerA.ID}).Error; err != nil {
		t.Fatal(err)
	}
	s.sale = models.Sale{ID: uuid.NewString(), StoreID: e.storeA.ID, ReceiptNo: "T-0001", DeviceID: "D1", CashierID: e.ownerA.ID, SyncedBy: e.ownerA.ID,
		Subtotal: 11000, Discount: 500, Total: 10500, Paid: 10500, Status: models.SaleCompleted, SoldAt: time.Now()}
	if err := e.db.Create(&s.sale).Error; err != nil {
		t.Fatal(err)
	}
	s.itemA, s.itemB = uuid.NewString(), uuid.NewString()
	e.db.Create(&models.SaleItem{ID: s.itemA, SaleID: s.sale.ID, StoreID: e.storeA.ID, ProductID: s.p1, Barcode: "111", Name: "Kopi A", Qty: 3, UnitPrice: 3000, CostPrice: 2000, LineTotal: 9000})
	e.db.Create(&models.SaleItem{ID: s.itemB, SaleID: s.sale.ID, StoreID: e.storeA.ID, ProductID: s.p2, Barcode: "222", Name: "Teh A", Qty: 2, UnitPrice: 1000, CostPrice: 600, LineTotal: 2000})
	e.db.Create(&models.Payment{SaleID: s.sale.ID, StoreID: e.storeA.ID, Method: method, Amount: 10500})
	return s
}

func (s *retSetup) ret(id string, lines []obj, extra obj) (int, obj) {
	body := obj{"id": id, "lines": lines}
	for k, v := range extra {
		body[k] = v
	}
	code, b := s.e.do("POST", "/api/sales/"+s.sale.ID+"/returns", s.tok, body)
	var o obj
	_ = json.Unmarshal(b, &o)
	return code, o
}

func rl(itemID string, qty int, restock bool) obj {
	return obj{"sale_item_id": itemID, "qty": qty, "restock": restock}
}

func (s *retSetup) stock(t *testing.T, id string) int {
	t.Helper()
	var p models.Product
	if err := s.e.db.Unscoped().First(&p, "id = ?", id).Error; err != nil {
		t.Fatal(err)
	}
	return p.Stock
}

func TestReturns_PartialThenRestAndStock(t *testing.T) {
	s := newRetSetup(t, models.PayCash)
	code, r1 := s.ret(uuid.NewString(), []obj{rl(s.itemA, 1, true), rl(s.itemB, 1, false)}, obj{"reason": "Salah beli", "shift_id": s.shift})
	if code != 201 || r1["total"].(float64) != 3817 || r1["method"] != "cash" || r1["shift_id"] != s.shift || r1["created_by"] != "Owner usaha-a" {
		t.Fatalf("retur 1: %d %v", code, r1)
	}
	if n := r1["number"].(string); len(n) != len("RT-20261211-0001") || n[:3] != "RT-" || n[len(n)-4:] != "0001" {
		t.Fatalf("nomor: %v", n)
	}
	// hanya baris masuk-stok yang menambah stok
	if a, b := s.stock(t, s.p1), s.stock(t, s.p2); a != 11 || b != 10 {
		t.Fatalf("stok setelah retur 1: kopi=%d teh=%d, want 11 dan 10", a, b)
	}
	var mv []models.StockMovement
	s.e.db.Where("reason = ?", models.ReasonReturn).Find(&mv)
	if len(mv) != 1 || mv[0].ProductID != s.p1 || mv[0].QtyChange != 1 || *mv[0].RefID != r1["id"] || mv[0].Note != r1["number"] {
		t.Fatalf("pergerakan: %+v", mv)
	}
	// detail struk: sisa berkurang
	_, b := s.e.do("GET", "/api/sales/"+s.sale.ID, s.tok, nil)
	d := decode(t, b)
	items := d["items"].([]any)
	var gotA, gotB obj
	for _, it := range items {
		m := it.(map[string]any)
		if m["id"] == s.itemA {
			gotA = m
		} else {
			gotB = m
		}
	}
	if gotA["returned_qty"].(float64) != 1 || gotA["remaining_qty"].(float64) != 2 || gotA["net_amount"].(float64) != 8591 || gotB["net_amount"].(float64) != 1909 || d["method"] != "cash" {
		t.Fatalf("detail: %v", d)
	}
	if len(d["returns"].([]any)) != 1 {
		t.Fatalf("daftar retur di struk: %v", d["returns"])
	}
	// retur sisa: jumlah semua retur = total struk persis
	code, r2 := s.ret(uuid.NewString(), []obj{rl(s.itemA, 2, true), rl(s.itemB, 1, true)}, nil)
	if code != 201 || r2["total"].(float64) != 6683 {
		t.Fatalf("retur 2: %d %v", code, r2)
	}
	if r1["total"].(float64)+r2["total"].(float64) != 10500 {
		t.Fatal("jumlah retur tidak sama dengan total struk")
	}
	if a, b := s.stock(t, s.p1), s.stock(t, s.p2); a != 13 || b != 11 {
		t.Fatalf("stok akhir: kopi=%d teh=%d, want 13 dan 11", a, b)
	}
	// semua sudah habis
	if c, _ := s.ret(uuid.NewString(), []obj{rl(s.itemA, 1, true)}, nil); c != 422 {
		t.Fatalf("retur melebihi sisa: %d, want 422", c)
	}
	// daftar struk menandai sudah diretur semua
	_, b = s.e.do("GET", "/api/sales?q=t-00", s.tok, nil)
	var list []obj
	_ = json.Unmarshal(b, &list)
	if len(list) != 1 || list[0]["fully_returned"] != true || list[0]["returned_total"].(float64) != 10500 || list[0]["method"] != "cash" {
		t.Fatalf("daftar struk: %s", b)
	}
	if _, b = s.e.do("GET", "/api/sales?q=tidak-ada", s.tok, nil); string(b) != "[]\n" {
		t.Fatalf("pencarian kosong: %s", b)
	}
	// daftar dan detail retur
	_, b = s.e.do("GET", "/api/returns", s.tok, nil)
	_ = json.Unmarshal(b, &list)
	if len(list) != 2 {
		t.Fatalf("daftar retur: %s", b)
	}
	if _, b = s.e.do("GET", "/api/returns?q=T-0001", s.tok, nil); len(b) < 10 {
		t.Fatalf("cari retur menurut struk: %s", b)
	}
	_, b = s.e.do("GET", "/api/returns/"+r2["id"].(string), s.tok, nil)
	if dd := decode(t, b); len(dd["items"].([]any)) != 2 || dd["receipt_no"] != "T-0001" {
		t.Fatalf("detail retur: %s", b)
	}
	// struk asal tidak berubah
	var sale models.Sale
	s.e.db.First(&sale, "id = ?", s.sale.ID)
	if sale.Status != models.SaleCompleted || sale.Total != 10500 {
		t.Fatalf("struk berubah: %+v", sale)
	}
}

func TestReturns_IdempotentAndValidation(t *testing.T) {
	s := newRetSetup(t, models.PayQRIS)
	id := uuid.NewString()
	code, r1 := s.ret(id, []obj{rl(s.itemA, 1, true)}, nil)
	if code != 201 {
		t.Fatalf("retur: %d %v", code, r1)
	}
	code, again := s.ret(id, []obj{rl(s.itemA, 1, true)}, nil)
	if code != 200 || again["number"] != r1["number"] || s.stock(t, s.p1) != 11 {
		t.Fatalf("kirim ulang harus 200 tanpa efek ganda: %d %v stok=%d", code, again, s.stock(t, s.p1))
	}
	if n := func() (n int64) { s.e.db.Model(&models.SaleReturn{}).Count(&n); return }(); n != 1 {
		t.Fatalf("jumlah retur = %d, want 1", n)
	}
	// id yang sama dipakai tenant lain -> 409
	if c, _ := s.e.do("POST", "/api/sales/"+s.sale.ID+"/returns", s.e.tokenFor("usaha-b"), obj{"id": id, "lines": []obj{rl(s.itemA, 1, true)}}); c != 404 {
		t.Fatalf("tenant lain: %d, want 404", c)
	}
	bad := map[string]struct {
		id    string
		lines []obj
		extra obj
	}{
		"id bukan uuid":            {"x", []obj{rl(s.itemA, 1, true)}, nil},
		"tanpa baris":              {uuid.NewString(), []obj{}, nil},
		"jumlah 0":                 {uuid.NewString(), []obj{rl(s.itemA, 0, true)}, nil},
		"jumlah negatif":           {uuid.NewString(), []obj{rl(s.itemA, -1, true)}, nil},
		"baris kembar":             {uuid.NewString(), []obj{rl(s.itemA, 1, true), rl(s.itemA, 1, true)}, nil},
		"tanpa restock":            {uuid.NewString(), []obj{{"sale_item_id": s.itemA, "qty": 1}}, nil},
		"barang bukan milik struk": {uuid.NewString(), []obj{rl(uuid.NewString(), 1, true)}, nil},
		"melebihi sisa":            {uuid.NewString(), []obj{rl(s.itemB, 3, true)}, nil},
		"alasan terlalu panjang":   {uuid.NewString(), []obj{rl(s.itemA, 1, true)}, obj{"reason": string(make([]rune, 201))}},
		"shift tak valid":          {uuid.NewString(), []obj{rl(s.itemA, 1, true)}, obj{"shift_id": "abc"}},
	}
	for name, c := range bad {
		if code, _ := s.ret(c.id, c.lines, c.extra); code != 422 {
			t.Errorf("%s: %d, want 422", name, code)
		}
	}
	if c, _ := s.e.do("POST", "/api/sales/"+s.sale.ID+"/returns", s.tok, obj{"id": uuid.NewString(), "lines": []obj{rl(s.itemA, 1, true)}, "x": 1}); c != 400 {
		t.Errorf("field tak dikenal: %d, want 400", c)
	}
	if c, _ := s.e.do("POST", "/api/sales/"+uuid.NewString()+"/returns", s.tok, obj{"id": uuid.NewString(), "lines": []obj{rl(s.itemA, 1, true)}}); c != 404 {
		t.Errorf("struk tak ada: %d, want 404", c)
	}
	// metode non-tunai: shift_id diabaikan
	code, r := s.ret(uuid.NewString(), []obj{rl(s.itemB, 1, true)}, obj{"shift_id": s.shift})
	if code != 201 || r["shift_id"] != nil || r["method"] != "qris" {
		t.Fatalf("qris dengan shift: %d %v", code, r)
	}
	// struk yang statusnya bukan completed
	s.e.db.Model(&models.Sale{}).Where("id = ?", s.sale.ID).Update("status", "void")
	if c, _ := s.ret(uuid.NewString(), []obj{rl(s.itemA, 1, true)}, nil); c != 409 {
		t.Errorf("struk bukan completed: %d, want 409", c)
	}
}

func TestReturns_CashShiftRules(t *testing.T) {
	s := newRetSetup(t, models.PayCash)
	// shift milik tenant lain / tidak ada
	if c, _ := s.ret(uuid.NewString(), []obj{rl(s.itemA, 1, true)}, obj{"shift_id": uuid.NewString()}); c != 422 {
		t.Fatalf("shift tak dikenal: %d, want 422", c)
	}
	// shift sudah ditutup
	now := time.Now()
	s.e.db.Model(&models.Shift{}).Where("id = ?", s.shift).Updates(map[string]any{"closed_at": now, "expected_cash": 110500, "counted_cash": 110500})
	if c, _ := s.ret(uuid.NewString(), []obj{rl(s.itemA, 1, true)}, obj{"shift_id": s.shift}); c != 422 {
		t.Fatalf("shift tertutup: %d, want 422", c)
	}
	// daftar shift terbuka
	s.e.db.Model(&models.Shift{}).Where("id = ?", s.shift).Update("closed_at", nil)
	_, b := s.e.do("GET", "/api/shifts/open", s.tok, nil)
	var open []obj
	_ = json.Unmarshal(b, &open)
	if len(open) != 1 || open[0]["id"] != s.shift || open[0]["cashier_name"] != "Owner usaha-a" {
		t.Fatalf("shift terbuka: %s", b)
	}
	// tanpa shift (kosong) tetap boleh
	if c, r := s.ret(uuid.NewString(), []obj{rl(s.itemB, 1, true)}, nil); c != 201 || r["shift_id"] != nil {
		t.Fatalf("tanpa shift: %d %v", c, r)
	}
}

func TestReturns_DailyAndStockReport(t *testing.T) {
	s := newRetSetup(t, models.PayCash)
	// retur 1: Kopi 1 masuk stok (2863; harga pokok 2000), Teh 1 rusak (954) -> dibebankan ke shift
	if c, r := s.ret(uuid.NewString(), []obj{rl(s.itemA, 1, true), rl(s.itemB, 1, false)}, obj{"shift_id": s.shift}); c != 201 {
		t.Fatalf("retur: %d %v", c, r)
	}
	// tutup shift: perangkat menghitung seharusnya 110500, fisik = 110500 - 3817 (retur tunai keluar)
	s.e.db.Model(&models.Shift{}).Where("id = ?", s.shift).Updates(map[string]any{"closed_at": time.Now(), "expected_cash": 110500, "counted_cash": 110500 - 3817})
	_, b := s.e.do("GET", "/api/reports/daily", s.tok, nil)
	d := decode(t, b)
	// sales: total 0 karena struk uji dibuat sold_at now (hari ini) -> ada. Cek angka retur.
	if d["returns_count"].(float64) != 1 || d["returns_total"].(float64) != 3817 || d["returns_cost"].(float64) != 2000 {
		t.Fatalf("retur di laporan: %s", b)
	}
	if d["net_total"].(float64) != d["total"].(float64)-3817 {
		t.Fatalf("net_total: %v vs total %v", d["net_total"], d["total"])
	}
	if want := d["gross_profit"].(float64) - 3817 + 2000; d["net_profit"].(float64) != want {
		t.Fatalf("net_profit = %v, want %v", d["net_profit"], want)
	}
	byPay := d["returns_by_payment"].([]any)
	if len(byPay) != 1 || byPay[0].(map[string]any)["method"] != "cash" || byPay[0].(map[string]any)["amount"].(float64) != 3817 {
		t.Fatalf("returns_by_payment: %v", byPay)
	}
	day := d["daily"].([]any)[0].(map[string]any)
	if day["returns_total"].(float64) != 3817 {
		t.Fatalf("daily returns_total: %v", day)
	}
	sh := d["shifts"].([]any)[0].(map[string]any)
	if sh["cash_refunds"].(float64) != 3817 || sh["difference"].(float64) != 0 || sh["expected_cash"].(float64) != 110500 {
		t.Fatalf("shift: %v", sh)
	}
	// laporan stok
	_, b = s.e.do("GET", "/api/reports/stock", s.tok, nil)
	var rep struct {
		Items []struct {
			ProductID string `json:"product_id"`
			Return    int64  `json:"return_qty"`
		}
	}
	_ = json.Unmarshal(b, &rep)
	got := map[string]int64{}
	for _, it := range rep.Items {
		got[it.ProductID] = it.Return
	}
	if got[s.p1] != 1 || got[s.p2] != 0 {
		t.Fatalf("return_qty: %v", got)
	}
}

func TestReturns_ConcurrentCannotExceedRemaining(t *testing.T) {
	s := newRetSetup(t, models.PayCash)
	var wg sync.WaitGroup
	codes := make([]int, 8)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i], _ = s.ret(uuid.NewString(), []obj{rl(s.itemA, 1, true)}, nil)
		}()
	}
	wg.Wait()
	ok := 0
	for _, c := range codes {
		if c == 201 {
			ok++
		}
	}
	if st := s.stock(t, s.p1); ok != 3 || st != 13 {
		t.Fatalf("berhasil=%d stok=%d (codes %v), want 3 dan 13", ok, st, codes)
	}
	var total int64
	s.e.db.Model(&models.SaleReturn{}).Select("COALESCE(SUM(total),0)").Scan(&total)
	if total != 8591 {
		t.Fatalf("total retur Kopi = %d, want 8591", total)
	}
}

func TestReturns_ConcurrentSameIDOnlyOnce(t *testing.T) {
	s := newRetSetup(t, models.PayCash)
	id := uuid.NewString()
	var wg sync.WaitGroup
	codes := make([]int, 6)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i], _ = s.ret(id, []obj{rl(s.itemA, 1, true)}, nil)
		}()
	}
	wg.Wait()
	created := 0
	for _, c := range codes {
		if c == 201 {
			created++
		} else if c != 200 {
			t.Fatalf("kode tak terduga %d (codes %v)", c, codes)
		}
	}
	if st := s.stock(t, s.p1); created != 1 || st != 11 {
		t.Fatalf("dibuat=%d stok=%d (codes %v), want 1 dan 11", created, st, codes)
	}
}

func TestReturns_DeletedProductAndIsolation(t *testing.T) {
	s := newRetSetup(t, models.PayCash)
	e := s.e
	// produk dihapus setelah terjual tetap menerima stok kembali
	e.db.Delete(&models.Product{}, "id = ?", s.p2)
	if c, r := s.ret(uuid.NewString(), []obj{rl(s.itemB, 1, true)}, nil); c != 201 {
		t.Fatalf("produk terhapus: %d %v", c, r)
	}
	if st := s.stock(t, s.p2); st != 11 {
		t.Fatalf("stok produk terhapus = %d, want 11", st)
	}
	_, b := e.do("GET", "/api/returns", s.tok, nil)
	var list []obj
	_ = json.Unmarshal(b, &list)
	retID := list[0]["id"].(string)

	tokB := e.tokenFor("usaha-b")
	for _, c := range []struct{ method, path string }{
		{"GET", "/api/sales/" + s.sale.ID}, {"GET", "/api/returns/" + retID},
	} {
		if code, _ := e.do(c.method, c.path, tokB, nil); code != 404 {
			t.Errorf("%s %s lintas tenant: %d, want 404", c.method, c.path, code)
		}
	}
	for _, p := range []string{"/api/sales", "/api/returns", "/api/shifts/open"} {
		if _, b := e.do("GET", p, tokB, nil); string(b) != "[]\n" {
			t.Errorf("%s bocor ke tenant B: %s", p, b)
		}
	}
	// modul dimatikan -> 403
	if err := tenancy.SetFeatures(e.db, e.tenA.ID, []string{features.ReportsStock}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/api/sales", "/api/sales/" + s.sale.ID, "/api/returns", "/api/returns/" + retID, "/api/shifts/open"} {
		if c, _ := e.do("GET", p, s.tok, nil); c != 403 {
			t.Errorf("%s dengan modul mati: %d, want 403", p, c)
		}
	}
	if c, _ := s.ret(uuid.NewString(), []obj{rl(s.itemA, 1, true)}, nil); c != 403 {
		t.Errorf("POST dengan modul mati: %d, want 403", c)
	}
	if c, _ := e.do("GET", "/api/returns", "", nil); c != 401 {
		t.Errorf("tanpa token: %d, want 401", c)
	}
	_ = fmt.Sprint
}
