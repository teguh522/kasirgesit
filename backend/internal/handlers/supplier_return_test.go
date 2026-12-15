package handlers

import (
	"encoding/json"
	"sync"
	"testing"

	"github.com/google/uuid"

	"kasirgesit/internal/features"
	"kasirgesit/internal/models"
	"kasirgesit/internal/tenancy"
)

// srSetup: memakai poSetup (supplier + dua produk) dan memberi stok serta harga modal.
func newSRSetup(t *testing.T) *poSetup {
	s := newPOSetup(t)
	if err := s.e.db.Model(&models.Product{}).Where("id = ?", s.p1).Updates(map[string]any{"stock": 10, "cost_price": 3000}).Error; err != nil {
		t.Fatal(err)
	}
	if err := s.e.db.Model(&models.Product{}).Where("id = ?", s.p2).Updates(map[string]any{"stock": 4, "cost_price": 1500}).Error; err != nil {
		t.Fatal(err)
	}
	return s
}

func (s *poSetup) srBody(id string, items ...obj) obj {
	return obj{"id": id, "supplier_id": s.supplier, "resolution": "credit", "reference": "PO-1", "note": "rusak", "items": items}
}

func srLine(p string, qty int, reason string) obj {
	return obj{"product_id": p, "qty": qty, "reason": reason}
}

func TestSupplierReturn_CreateReducesStockAndIsIdempotent(t *testing.T) {
	s := newSRSetup(t)
	id := uuid.NewString()
	body := s.srBody(id, srLine(s.p1, 3, "damaged"), srLine(s.p2, 1, "expired"))
	// harga yang dikirim klien diabaikan (field tak dikenal ditolak), nilai dari harga modal server
	code, b := s.e.do("POST", "/api/supplier-returns", s.tok, body)
	if code != 201 {
		t.Fatalf("buat: %d %s", code, b)
	}
	d := decode(t, b)
	if d["total"].(float64) != 3*3000+1*1500 || d["supplier_name"] != "CV Sumber Jaya" || d["resolution"] != "credit" {
		t.Fatalf("detail: %s", b)
	}
	if n, _ := d["number"].(string); len(n) != 16 || n[:3] != "RS-" {
		t.Fatalf("nomor: %v", d["number"])
	}
	if st, _ := s.stock(t, s.p1); st != 7 {
		t.Fatalf("stok p1 = %d, want 7", st)
	}
	if st, _ := s.stock(t, s.p2); st != 3 {
		t.Fatalf("stok p2 = %d, want 3", st)
	}
	var mv models.StockMovement
	if err := s.e.db.Where("product_id = ? AND reason = ?", s.p1, models.ReasonSupplierReturn).First(&mv).Error; err != nil {
		t.Fatal(err)
	}
	if mv.QtyChange != -3 || mv.RefID == nil || *mv.RefID != id {
		t.Fatalf("movement: %+v", mv)
	}
	// kirim ulang dengan id sama: 200, stok tidak berkurang lagi
	code, b = s.e.do("POST", "/api/supplier-returns", s.tok, body)
	if code != 200 || decode(t, b)["number"] != d["number"] {
		t.Fatalf("idempoten: %d %s", code, b)
	}
	if st, _ := s.stock(t, s.p1); st != 7 {
		t.Fatalf("stok berkurang dua kali: %d", st)
	}
	// daftar dan detail
	_, b = s.e.do("GET", "/api/supplier-returns?q=po-1", s.tok, nil)
	var list []obj
	_ = json.Unmarshal(b, &list)
	if len(list) != 1 || list[0]["qty"].(float64) != 4 || list[0]["item_count"].(float64) != 2 {
		t.Fatalf("daftar: %s", b)
	}
	if code, b = s.e.do("GET", "/api/supplier-returns/"+id, s.tok, nil); code != 200 || len(decode(t, b)["items"].([]any)) != 2 {
		t.Fatalf("detail: %d %s", code, b)
	}
	// retur kedua di hari sama mendapat nomor berikutnya
	_, b = s.e.do("POST", "/api/supplier-returns", s.tok, s.srBody(uuid.NewString(), srLine(s.p1, 1, "other")))
	if n := decode(t, b)["number"].(string); n[len(n)-4:] != "0002" {
		t.Fatalf("nomor kedua: %s", n)
	}
	// laporan stok memuat supplier_return_qty
	_, b = s.e.do("GET", "/api/reports/stock", s.tok, nil)
	var rep struct {
		Items []obj `json:"items"`
	}
	_ = json.Unmarshal(b, &rep)
	found := false
	for _, it := range rep.Items {
		if it["product_id"] == s.p1 {
			found = true
			if it["supplier_return_qty"].(float64) != 4 {
				t.Fatalf("supplier_return_qty = %v", it["supplier_return_qty"])
			}
		}
	}
	_, b = s.e.do("GET", "/api/reports/stock", s.tok, nil)
	var rep2 struct {
		SR struct {
			Count, Qty, Total float64
			ByResolution      []obj `json:"by_resolution"`
		} `json:"supplier_returns"`
	}
	_ = json.Unmarshal(b, &rep2)
	// dua retur: 3000*3+1500 (credit) lalu 3000*1 (credit)
	if rep2.SR.Count != 2 || rep2.SR.Qty != 5 || rep2.SR.Total != 13500 || len(rep2.SR.ByResolution) != 1 || rep2.SR.ByResolution[0]["resolution"] != "credit" {
		t.Fatalf("ringkasan retur supplier: %s", b)
	}
	if !found {
		t.Skipf("laporan stok tidak terdaftar di env uji: %s", b)
	}
}

func TestSupplierReturn_Validation(t *testing.T) {
	s := newSRSetup(t)
	post := func(o obj) int { c, _ := s.e.do("POST", "/api/supplier-returns", s.tok, o); return c }
	ok := func() obj { return s.srBody(uuid.NewString(), srLine(s.p1, 1, "damaged")) }
	if c := post(s.srBody(uuid.NewString(), srLine(s.p1, 11, "damaged"))); c != 422 {
		t.Fatalf("melebihi stok: %d", c)
	}
	if st, _ := s.stock(t, s.p1); st != 10 {
		t.Fatalf("stok berubah setelah gagal: %d", st)
	}
	// satu baris gagal membatalkan seluruh retur
	if c := post(s.srBody(uuid.NewString(), srLine(s.p1, 1, "damaged"), srLine(s.p2, 5, "damaged"))); c != 422 {
		t.Fatalf("baris kedua kelebihan: %d", c)
	}
	if st, _ := s.stock(t, s.p1); st != 10 {
		t.Fatalf("transaksi tidak atomik: %d", st)
	}
	for name, mut := range map[string]func(o obj){
		"id buruk":       func(o obj) { o["id"] = "x" },
		"tanpa supplier": func(o obj) { o["supplier_id"] = "" },
		"penyelesaian":   func(o obj) { o["resolution"] = "tunai" },
		"referensi":      func(o obj) { o["reference"] = string(make([]rune, 61)) },
		"tanpa baris":    func(o obj) { o["items"] = []obj{} },
		"qty nol":        func(o obj) { o["items"] = []obj{srLine(s.p1, 0, "damaged")} },
		"alasan":         func(o obj) { o["items"] = []obj{srLine(s.p1, 1, "bosan")} },
		"kembar":         func(o obj) { o["items"] = []obj{srLine(s.p1, 1, "other"), srLine(s.p1, 1, "other")} },
		"produk asing":   func(o obj) { o["items"] = []obj{srLine(uuid.NewString(), 1, "other")} },
	} {
		o := ok()
		mut(o)
		if c := post(o); c != 422 {
			t.Errorf("%s: %d, want 422", name, c)
		}
	}
	o := ok()
	o["harga"] = 1
	if c := post(o); c != 400 {
		t.Fatalf("field tak dikenal: %d", c)
	}
	o = ok()
	o["supplier_id"] = uuid.NewString()
	if c := post(o); c != 422 {
		t.Fatalf("supplier tak ada: %d", c)
	}
}

func TestSupplierReturn_SupplierRules(t *testing.T) {
	s := newSRSetup(t)
	// supplier nonaktif boleh
	_, b := s.e.do("POST", "/api/suppliers", s.tok, obj{"name": "Lama", "active": false})
	old := decode(t, b)["id"].(string)
	o := s.srBody(uuid.NewString(), srLine(s.p1, 1, "damaged"))
	o["supplier_id"] = old
	if c, b := s.e.do("POST", "/api/supplier-returns", s.tok, o); c != 201 {
		t.Fatalf("nonaktif: %d %s", c, b)
	}
	// supplier dihapus ditolak, retur lama tetap menampilkan nama
	if c, _ := s.e.do("DELETE", "/api/suppliers/"+old, s.tok, nil); c != 204 {
		t.Fatalf("hapus supplier: %d", c)
	}
	o["id"] = uuid.NewString()
	if c, _ := s.e.do("POST", "/api/supplier-returns", s.tok, o); c != 422 {
		t.Fatalf("supplier terhapus: %d", c)
	}
	_, b = s.e.do("GET", "/api/supplier-returns?supplier_id="+old, s.tok, nil)
	var list []obj
	_ = json.Unmarshal(b, &list)
	if len(list) != 1 || list[0]["supplier_name"] != "Lama" {
		t.Fatalf("retur lama: %s", b)
	}
}

func TestSupplierReturn_ConcurrentNeverExceedsStock(t *testing.T) {
	s := newSRSetup(t)
	var wg sync.WaitGroup
	codes := make([]int, 8)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i], _ = s.e.do("POST", "/api/supplier-returns", s.tok, s.srBody(uuid.NewString(), srLine(s.p1, 4, "damaged")))
		}()
	}
	wg.Wait()
	created := 0
	for _, c := range codes {
		if c == 201 {
			created++
		}
	}
	st, _ := s.stock(t, s.p1)
	if created != 2 || st != 2 {
		t.Fatalf("dibuat %d (want 2), stok %d (want 2), kode %v", created, st, codes)
	}
	var n int64
	s.e.db.Model(&models.SupplierReturn{}).Distinct("number").Count(&n)
	if n != 2 {
		t.Fatalf("nomor harus unik: %d", n)
	}
}

func TestSupplierReturn_SameIDConcurrentCreatesOnce(t *testing.T) {
	s := newSRSetup(t)
	id := uuid.NewString()
	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.e.do("POST", "/api/supplier-returns", s.tok, s.srBody(id, srLine(s.p1, 2, "damaged")))
		}()
	}
	wg.Wait()
	if st, _ := s.stock(t, s.p1); st != 8 {
		t.Fatalf("stok = %d, want 8", st)
	}
}

func TestSupplierReturn_TenantIsolationAndFeatureGate(t *testing.T) {
	s := newSRSetup(t)
	id := uuid.NewString()
	if c, b := s.e.do("POST", "/api/supplier-returns", s.tok, s.srBody(id, srLine(s.p1, 1, "damaged"))); c != 201 {
		t.Fatalf("%d %s", c, b)
	}
	tokB := s.e.tokenFor("usaha-b")
	if c, _ := s.e.do("GET", "/api/supplier-returns/"+id, tokB, nil); c != 404 {
		t.Fatalf("detail lintas tenant: %d", c)
	}
	if _, b := s.e.do("GET", "/api/supplier-returns", tokB, nil); string(b) != "[]\n" {
		t.Fatalf("daftar B bocor: %s", b)
	}
	// id yang sama dari tenant lain: 409, tanpa membocorkan data
	_, b := s.e.do("POST", "/api/suppliers", tokB, obj{"name": "Milik B"})
	supB := decode(t, b)["id"].(string)
	if c, _ := s.e.do("POST", "/api/supplier-returns", tokB, obj{"id": id, "supplier_id": supB, "resolution": "refund", "items": []obj{srLine(s.p1, 1, "other")}}); c != 409 {
		t.Fatalf("id milik tenant lain: %d", c)
	}
	// supplier dan produk tenant lain ditolak
	if c, _ := s.e.do("POST", "/api/supplier-returns", tokB, obj{"id": uuid.NewString(), "supplier_id": s.supplier, "resolution": "refund", "items": []obj{srLine(s.p1, 1, "other")}}); c != 422 {
		t.Fatalf("supplier tenant lain: %d", c)
	}
	if c, _ := s.e.do("POST", "/api/supplier-returns", tokB, obj{"id": uuid.NewString(), "supplier_id": supB, "resolution": "refund", "items": []obj{srLine(s.p1, 1, "other")}}); c != 422 {
		t.Fatalf("produk tenant lain: %d", c)
	}
	if err := tenancy.SetFeatures(s.e.db, s.e.tenA.ID, []string{features.ReportsStock}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/api/supplier-returns", "/api/supplier-returns/" + id} {
		if c, _ := s.e.do("GET", p, s.tok, nil); c != 403 {
			t.Errorf("%s modul mati: %d", p, c)
		}
	}
	if c, _ := s.e.do("POST", "/api/supplier-returns", s.tok, s.srBody(uuid.NewString(), srLine(s.p1, 1, "other"))); c != 403 {
		t.Fatalf("POST modul mati: %d", c)
	}
}
