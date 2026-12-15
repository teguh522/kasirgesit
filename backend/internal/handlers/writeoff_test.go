package handlers

import (
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"kasirgesit/internal/audit"
	"kasirgesit/internal/features"
	"kasirgesit/internal/models"
	"kasirgesit/internal/tenancy"
)

type woSetup struct {
	e       *tenantEnv
	owner   string
	cashier string
	cashTok string
	cashID  string
	p1, p2  string
}

func newWOSetup(t *testing.T) *woSetup {
	e := newTenantEnv(t)
	hash, _ := bcrypt.GenerateFromPassword([]byte("1234"), bcrypt.MinCost)
	k := models.User{TenantID: e.tenA.ID, Username: "kasir", Name: "Kasir Dua", Role: models.RoleCashier, PasswordHash: string(hash), Active: true}
	e.db.Create(&k)
	e.db.Create(&models.UserStore{UserID: k.ID, StoreID: e.storeA.ID})
	teh := models.Product{StoreID: e.storeA.ID, Barcode: "222", Name: "Teh A", Unit: "box", SellPrice: 5000, Active: true}
	if err := e.db.Create(&teh).Error; err != nil {
		t.Fatal(err)
	}
	e.db.Model(&models.Product{}).Where("id = ?", e.prodA.ID).Updates(map[string]any{"stock": 10, "cost_price": 3000})
	e.db.Model(&models.Product{}).Where("id = ?", teh.ID).Updates(map[string]any{"stock": 2, "cost_price": 1500})
	return &woSetup{e: e, owner: e.tokenFor("usaha-a"), cashier: k.ID, cashTok: e.tokenForUser("usaha-a", "kasir", "1234"), cashID: k.ID, p1: e.prodA.ID, p2: teh.ID}
}

func (s *woSetup) report(id, product string, qty int, reason string) obj {
	return obj{"id": id, "product_id": product, "qty": qty, "reason": reason, "note": "jatuh", "reported_by": s.cashID, "reported_at": time.Now().Format(time.RFC3339)}
}

type woResults struct {
	Results []struct{ ID, Status, Number, Error string } `json:"results"`
}

func (s *woSetup) send(tok string, reports ...obj) (int, woResults) {
	s.e.t.Helper()
	c, b := s.e.do("POST", "/api/sync/writeoffs", tok, obj{"reports": reports})
	var r woResults
	_ = json.Unmarshal(b, &r)
	return c, r
}

func (s *woSetup) stock(t *testing.T, id string) int {
	t.Helper()
	var p models.Product
	if err := s.e.db.Unscoped().First(&p, "id = ?", id).Error; err != nil {
		t.Fatal(err)
	}
	return p.Stock
}

func (s *woSetup) act(id, action string, body any) (int, obj) {
	c, b := s.e.do("POST", "/api/writeoffs/"+id+"/"+action, s.owner, body)
	var o obj
	_ = json.Unmarshal(b, &o)
	return c, o
}

func TestWriteoff_CashierReportsWithoutChangingStock(t *testing.T) {
	s := newWOSetup(t)
	id := uuid.NewString()
	c, r := s.send(s.cashTok, s.report(id, s.p1, 3, "damaged"))
	if c != 200 || len(r.Results) != 1 || r.Results[0].Status != "created" || len(r.Results[0].Number) != 16 {
		t.Fatalf("lapor: %d %+v", c, r)
	}
	if st := s.stock(t, s.p1); st != 10 {
		t.Fatalf("stok berubah saat lapor: %d", st)
	}
	if _, r := s.send(s.cashTok, s.report(id, s.p1, 3, "damaged")); r.Results[0].Status != "duplicate" {
		t.Fatalf("duplikat: %+v", r)
	}
	var n int64
	s.e.db.Model(&models.StockWriteoff{}).Count(&n)
	if n != 1 {
		t.Fatalf("harus satu laporan: %d", n)
	}
	// kasir tidak boleh melihat daftar maupun memutuskan
	if c, _ := s.e.do("GET", "/api/writeoffs", s.cashTok, nil); c != 403 {
		t.Fatalf("kasir list: %d", c)
	}
	if c, _ := s.e.do("POST", "/api/writeoffs/"+id+"/approve", s.cashTok, obj{}); c != 403 {
		t.Fatalf("kasir approve: %d", c)
	}
	if c, _ := s.e.do("POST", "/api/writeoffs", s.cashTok, s.report(uuid.NewString(), s.p1, 1, "other")); c != 403 {
		t.Fatalf("kasir catat langsung: %d", c)
	}
	var logs int64
	s.e.db.Model(&models.ActivityLog{}).Where("action = ?", audit.WriteoffReport).Count(&logs)
	if logs != 1 {
		t.Fatalf("log lapor: %d", logs)
	}
}

func TestWriteoff_ReportValidation(t *testing.T) {
	s := newWOSetup(t)
	bad := func(name string, mut func(o obj)) {
		o := s.report(uuid.NewString(), s.p1, 1, "damaged")
		mut(o)
		_, r := s.send(s.cashTok, o)
		if len(r.Results) != 1 || r.Results[0].Status != "rejected" || r.Results[0].Error == "" {
			t.Errorf("%s: %+v", name, r)
		}
	}
	bad("id", func(o obj) { o["id"] = "x" })
	bad("produk", func(o obj) { o["product_id"] = uuid.NewString() })
	bad("qty nol", func(o obj) { o["qty"] = 0 })
	bad("qty besar", func(o obj) { o["qty"] = 10000 })
	bad("alasan", func(o obj) { o["reason"] = "bosan" })
	bad("catatan", func(o obj) { o["note"] = string(make([]rune, 201)) })
	bad("waktu", func(o obj) { o["reported_at"] = "kemarin" })
	bad("pelapor", func(o obj) { o["reported_by"] = uuid.NewString() })
	if c, _ := s.send(s.cashTok); c != 400 {
		t.Fatalf("kosong: %d", c)
	}
	// produk tenant lain ditolak
	tokB := s.e.tokenFor("usaha-b")
	_, r := s.send(tokB, obj{"id": uuid.NewString(), "product_id": s.p1, "qty": 1, "reason": "other", "reported_by": s.e.ownerB.ID, "reported_at": time.Now().Format(time.RFC3339)})
	if r.Results[0].Status != "rejected" {
		t.Fatalf("produk tenant lain: %+v", r)
	}
}

func TestWriteoff_ApproveReducesStockAndRecordsLoss(t *testing.T) {
	s := newWOSetup(t)
	id := uuid.NewString()
	s.send(s.cashTok, s.report(id, s.p1, 4, "expired"))
	c, o := s.act(id, "approve", obj{"qty": 3, "note": "sebagian"})
	if c != 200 || o["status"] != "approved" || o["approved_qty"].(float64) != 3 || o["loss"].(float64) != 9000 || o["unit_cost"].(float64) != 3000 {
		t.Fatalf("approve: %d %v", c, o)
	}
	if o["reported_by"] != "Kasir Dua" || o["decided_by"] == "" {
		t.Fatalf("nama: %v", o)
	}
	if st := s.stock(t, s.p1); st != 7 {
		t.Fatalf("stok = %d, want 7", st)
	}
	var mv models.StockMovement
	if err := s.e.db.Where("product_id = ? AND reason = ?", s.p1, models.ReasonWriteoff).First(&mv).Error; err != nil || mv.QtyChange != -3 || mv.RefID == nil || *mv.RefID != id {
		t.Fatalf("movement: %+v %v", mv, err)
	}
	if c, _ := s.act(id, "approve", obj{}); c != 409 {
		t.Fatalf("approve dua kali: %d", c)
	}
	if c, _ := s.act(id, "reject", obj{"note": "x"}); c != 409 {
		t.Fatalf("reject setelah approve: %d", c)
	}
	// jumlah di luar batas, stok kurang
	id2 := uuid.NewString()
	s.send(s.cashTok, s.report(id2, s.p2, 5, "damaged"))
	if c, _ := s.act(id2, "approve", obj{"qty": 6}); c != 422 {
		t.Fatalf("qty > dilaporkan: %d", c)
	}
	if c, _ := s.act(id2, "approve", obj{}); c != 422 {
		t.Fatalf("stok kurang: %d", c)
	}
	if st := s.stock(t, s.p2); st != 2 {
		t.Fatalf("stok p2 berubah: %d", st)
	}
	if c, o := s.act(id2, "approve", obj{"qty": 2}); c != 200 || o["loss"].(float64) != 3000 {
		t.Fatalf("approve 2: %d %v", c, o)
	}
}

func TestWriteoff_RejectNeedsNoteAndKeepsStock(t *testing.T) {
	s := newWOSetup(t)
	id := uuid.NewString()
	s.send(s.cashTok, s.report(id, s.p1, 2, "other"))
	if c, _ := s.act(id, "reject", obj{"note": "  "}); c != 422 {
		t.Fatalf("tanpa catatan: %d", c)
	}
	c, o := s.act(id, "reject", obj{"note": "Masih layak jual"})
	if c != 200 || o["status"] != "rejected" || o["decision_note"] != "Masih layak jual" {
		t.Fatalf("reject: %d %v", c, o)
	}
	if st := s.stock(t, s.p1); st != 10 {
		t.Fatalf("stok: %d", st)
	}
}

func TestWriteoff_AdminDirectIsIdempotent(t *testing.T) {
	s := newWOSetup(t)
	id := uuid.NewString()
	body := obj{"id": id, "product_id": s.p1, "qty": 2, "reason": "damaged", "note": "pecah"}
	c, b := s.e.do("POST", "/api/writeoffs", s.owner, body)
	if c != 201 || decode(t, b)["status"] != "approved" || decode(t, b)["loss"].(float64) != 6000 {
		t.Fatalf("langsung: %d %s", c, b)
	}
	if c, _ := s.e.do("POST", "/api/writeoffs", s.owner, body); c != 200 {
		t.Fatalf("ulang: %d", c)
	}
	if st := s.stock(t, s.p1); st != 8 {
		t.Fatalf("stok = %d, want 8", st)
	}
	tokB := s.e.tokenFor("usaha-b")
	if c, _ := s.e.do("POST", "/api/writeoffs", tokB, body); c != 409 {
		t.Fatalf("id tenant lain: %d", c)
	}
	body["id"] = uuid.NewString()
	body["qty"] = 11
	if c, _ := s.e.do("POST", "/api/writeoffs", s.owner, body); c != 422 {
		t.Fatalf("stok kurang: %d", c)
	}
}

func TestWriteoff_ConcurrentApproveOnlyOnce(t *testing.T) {
	s := newWOSetup(t)
	id := uuid.NewString()
	s.send(s.cashTok, s.report(id, s.p1, 3, "damaged"))
	var wg sync.WaitGroup
	codes := make([]int, 6)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i], _ = s.act(id, "approve", obj{})
		}()
	}
	wg.Wait()
	ok := 0
	for _, c := range codes {
		if c == 200 {
			ok++
		}
	}
	if ok != 1 || s.stock(t, s.p1) != 7 {
		t.Fatalf("ok=%d stok=%d kode=%v", ok, s.stock(t, s.p1), codes)
	}
}

func TestWriteoff_ListAndTenantIsolationAndFeatureGate(t *testing.T) {
	s := newWOSetup(t)
	a, b := uuid.NewString(), uuid.NewString()
	s.send(s.cashTok, s.report(a, s.p1, 1, "damaged"), s.report(b, s.p2, 1, "expired"))
	s.act(a, "approve", obj{})
	_, body := s.e.do("GET", "/api/writeoffs?status=pending", s.owner, nil)
	var list struct {
		Pending int   `json:"pending_count"`
		Items   []obj `json:"items"`
	}
	_ = json.Unmarshal(body, &list)
	if list.Pending != 1 || len(list.Items) != 1 || list.Items[0]["id"] != b {
		t.Fatalf("pending: %s", body)
	}
	_, body = s.e.do("GET", "/api/writeoffs?q=teh", s.owner, nil)
	_ = json.Unmarshal(body, &list)
	if len(list.Items) != 1 {
		t.Fatalf("cari: %s", body)
	}
	if c, _ := s.e.do("GET", "/api/writeoffs?status=aneh", s.owner, nil); c != 422 {
		t.Fatalf("status aneh: %d", c)
	}
	tokB := s.e.tokenFor("usaha-b")
	if _, body := s.e.do("GET", "/api/writeoffs", tokB, nil); string(body) != "{\"items\":[],\"pending_count\":0}\n" {
		t.Fatalf("daftar B bocor: %s", body)
	}
	if c, _ := s.e.do("POST", "/api/writeoffs/"+b+"/approve", tokB, obj{}); c != 404 {
		t.Fatalf("approve lintas tenant: %d", c)
	}
	if err := tenancy.SetFeatures(s.e.db, s.e.tenA.ID, []string{features.ReportsStock}); err != nil {
		t.Fatal(err)
	}
	if c, _ := s.e.do("GET", "/api/writeoffs", s.owner, nil); c != 403 {
		t.Fatalf("modul mati list: %d", c)
	}
	if c, _ := s.send(s.cashTok, s.report(uuid.NewString(), s.p1, 1, "other")); c != 403 {
		t.Fatalf("modul mati sync: %d", c)
	}
}

func TestWriteoff_ReportsShowLoss(t *testing.T) {
	s := newWOSetup(t)
	a, b := uuid.NewString(), uuid.NewString()
	s.send(s.cashTok, s.report(a, s.p1, 3, "damaged"), s.report(b, s.p2, 2, "expired"))
	s.act(a, "approve", obj{}) // 9000
	s.act(b, "approve", obj{}) // 3000
	_, body := s.e.do("GET", "/api/reports/stock", s.owner, nil)
	var rep struct {
		Writeoffs struct {
			Count, Qty, Loss float64
			ByReason         []obj `json:"by_reason"`
		}
		Items []obj `json:"items"`
	}
	_ = json.Unmarshal(body, &rep)
	if rep.Writeoffs.Count != 2 || rep.Writeoffs.Qty != 5 || rep.Writeoffs.Loss != 12000 || len(rep.Writeoffs.ByReason) != 2 || rep.Writeoffs.ByReason[0]["reason"] != "damaged" {
		t.Fatalf("ringkasan stok: %s", body)
	}
	found := false
	for _, it := range rep.Items {
		if it["product_id"] == s.p1 {
			found = true
			if it["writeoff_qty"].(float64) != 3 {
				t.Fatalf("writeoff_qty: %v", it["writeoff_qty"])
			}
		}
	}
	if !found {
		t.Fatalf("produk tidak ada di laporan: %s", body)
	}
	_, body = s.e.do("GET", "/api/reports/daily", s.owner, nil)
	var day struct {
		Count float64 `json:"writeoff_count"`
		Loss  float64 `json:"writeoff_loss"`
		After float64 `json:"profit_after_writeoff"`
		Net   float64 `json:"net_profit"`
		Daily []struct {
			WriteoffLoss float64 `json:"writeoff_loss"`
		} `json:"daily"`
	}
	_ = json.Unmarshal(body, &day)
	if day.Count != 2 || day.Loss != 12000 || day.After != day.Net-12000 || len(day.Daily) != 1 || day.Daily[0].WriteoffLoss != 12000 {
		t.Fatalf("laporan harian: %s", body)
	}
}
