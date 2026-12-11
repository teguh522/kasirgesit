package handlers

import (
	"encoding/json"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"kasirgesit/internal/models"
	"strings"
	"testing"

	"kasirgesit/internal/audit"
)

type activityPage struct {
	Items []struct {
		UserName string `json:"user_name"`
		Role     string `json:"role"`
		StoreID  uint   `json:"store_id"`
		Action   string `json:"action"`
		Summary  string `json:"summary"`
	} `json:"items"`
	Total int `json:"total"`
}

func (e *tenantEnv) activity(tok, query string) (int, activityPage) {
	e.t.Helper()
	s, b := e.do("GET", "/api/activity-logs"+query, tok, nil)
	var p activityPage
	_ = json.Unmarshal(b, &p)
	return s, p
}

func TestActivity_RecordsAndReads(t *testing.T) {
	e := newTenantEnv(t)
	tok := e.tokenFor("usaha-a")

	// ubah harga jual (1000 -> 1500) dan nama
	body := map[string]any{"barcode": "111", "name": "Kopi A Besar", "sell_price": 1500, "cost_price": 0, "stock": 0, "min_stock": 0, "unit": "pcs"}
	if s, b := e.do("PUT", "/api/products/"+e.prodA.ID, tok, body); s != 200 {
		t.Fatalf("ubah produk: %d %s", s, b)
	}
	// ubah tanpa perubahan: tidak dicatat
	body["name"] = "Kopi A Besar"
	e.do("PUT", "/api/products/"+e.prodA.ID, tok, body)
	// tambah admin, ganti sandi sendiri, tambah toko
	if s, b := e.do("POST", "/api/users", tok, map[string]any{"username": "sari", "name": "Sari", "role": "admin", "password": "rahasia-sari-1", "store_ids": []uint{e.storeA.ID}}); s != 201 {
		t.Fatalf("buat admin: %d %s", s, b)
	}
	s0, b0 := e.changePw(tok, "rahasia123", "sandi-baru-rahasia")
	if s0 != 200 {
		t.Fatalf("ganti sandi: %d", s0)
	}
	tok = tokenIn(b0) // token lama dicabut oleh ganti sandi (tahap 16)
	if s, b := e.do("POST", "/api/stores", tok, map[string]any{"name": "Cabang Dua"}); s != 201 {
		t.Fatalf("buat toko: %d %s", s, b)
	}

	s, p := e.activity(tok, "")
	if s != 200 || p.Total != 5 {
		t.Fatalf("status %d total %d (harus 5: login, ubah produk sekali, pengguna, sandi, toko)", s, p.Total)
	}
	got := map[string]string{}
	for _, it := range p.Items {
		got[it.Action] = it.Summary
		if it.UserName != "Owner usaha-a" || it.Role != "owner" {
			t.Errorf("pelaku salah: %+v", it)
		}
	}
	for _, it := range p.Items {
		wantStore := e.storeA.ID
		if it.Action != audit.ProductUpdate {
			wantStore = 0 // user.create, branch.create, auth.password_change: tingkat usaha
		}
		if it.StoreID != wantStore {
			t.Errorf("%s: store_id %d, want %d", it.Action, it.StoreID, wantStore)
		}
	}
	if sm := got[audit.ProductUpdate]; !strings.Contains(sm, "harga jual Rp 1.000 menjadi Rp 1.500") || !strings.Contains(sm, "nama Kopi A menjadi Kopi A Besar") {
		t.Errorf("ringkasan produk: %q", sm)
	}
	if !strings.Contains(got[audit.UserCreate], "Sari") || !strings.Contains(got[audit.BranchCreate], "Cabang Dua") || got[audit.PasswordChange] == "" {
		t.Errorf("ringkasan lain: %v", got)
	}
	for _, sm := range got {
		if strings.Contains(sm, "rahasia") {
			t.Errorf("ringkasan membocorkan sandi: %q", sm)
		}
	}
	// urutan terbaru dulu
	if p.Items[0].Action != audit.BranchCreate {
		t.Errorf("urutan: %s", p.Items[0].Action)
	}

	// filter dan paging
	if _, f := e.activity(tok, "?action=user.create"); f.Total != 1 || f.Items[0].Action != audit.UserCreate {
		t.Errorf("filter action: %+v", f)
	}
	if _, f := e.activity(tok, "?per_page=2&page=2"); len(f.Items) != 2 || f.Total != 5 {
		t.Errorf("paging: %+v", f)
	}
	if _, f := e.activity(tok, "?from=2000-01-01&to=2000-01-02"); f.Total != 0 {
		t.Errorf("rentang tanggal lama: %+v", f)
	}
	for _, q := range []string{"?action=ngawur", "?user_id=bukan-uuid", "?from=kemarin", "?page=0", "?per_page=101", "?store_id=x"} {
		if s, _ := e.activity(tok, q); s != 422 {
			t.Errorf("%s: %d, want 422", q, s)
		}
	}
}

func TestActivity_AccessAndIsolation(t *testing.T) {
	e := newTenantEnv(t)
	tokA := e.tokenFor("usaha-a")
	e.do("POST", "/api/users", tokA, map[string]any{"username": "sari", "name": "Sari", "role": "admin", "password": "rahasia-sari-1", "store_ids": []uint{e.storeA.ID}})

	admin := e.tokenForUser("usaha-a", "sari", "rahasia-sari-1")
	if s, _ := e.activity(admin, ""); s != 403 {
		t.Fatalf("admin harus 403, dapat %d", s)
	}
	if s, _ := e.activity("", ""); s != 401 {
		t.Fatalf("tanpa token harus 401, dapat %d", s)
	}
	// owner tenant lain tidak melihat catatan tenant A
	tokB := e.tokenFor("usaha-b")
	if s, p := e.activity(tokB, "?action=user.create"); s != 200 || p.Total != 0 {
		t.Fatalf("isolasi tenant: %d %+v", s, p)
	}
	// admin mengubah produk: tercatat dengan peran admin, terlihat oleh owner
	e.do("PUT", "/api/products/"+e.prodA.ID, admin, map[string]any{"barcode": "111", "name": "Kopi A", "sell_price": 2000, "unit": "pcs"})
	_, p := e.activity(tokA, "?action=product.update")
	if p.Total != 1 || p.Items[0].Role != "admin" || p.Items[0].UserName != "Sari" || p.Items[0].StoreID != e.storeA.ID {
		t.Fatalf("catatan admin: %+v", p)
	}
}

// auditRows mengembalikan ringkasan catatan untuk satu tindakan (urut lama ke baru).
func auditRows(db *gorm.DB, action string) []string {
	var rows []models.ActivityLog
	db.Where("action = ?", action).Order("id").Find(&rows)
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.Summary
	}
	return out
}

func TestActivity_RestockAndImport(t *testing.T) {
	e := newEnv(t)
	admin := e.token(e.admin, models.RoleAdmin, 1)
	e.restock(admin, e.p1, map[string]any{"qty": 24, "cost_price": 13000})
	e.restock(admin, e.p1, map[string]any{"qty": 0}) // ditolak: tidak dicatat
	if r := auditRows(e.db, audit.ProductRestock); len(r) != 1 || !strings.Contains(r[0], "+24 (stok 10 menjadi 34)") || !strings.Contains(r[0], "Rp 13.000") {
		t.Fatalf("restock: %v", r)
	}
	e.importRows(admin, []map[string]any{row("777", "Wafer", 5000, 12)})
	e.importRows(admin, []map[string]any{{"barcode": "", "name": ""}}) // ditolak
	if r := auditRows(e.db, audit.ProductImport); len(r) != 1 || !strings.Contains(r[0], "1 produk baru, 0 produk diperbarui") {
		t.Fatalf("impor: %v", r)
	}
}

func TestActivity_OpnameReturnAndPO(t *testing.T) {
	o := newOpSetup(t)
	id := o.start(t)["id"].(string)
	o.count(id, line(o.p1, 4))
	o.act(id, "complete")
	o.act(id, "complete") // kedua ditolak: tidak dicatat lagi
	if r := auditRows(o.e.db, audit.OpnameComplete); len(r) != 1 || !strings.Contains(r[0], "1 produk dihitung, 1 berselisih, selisih bersih -6") {
		t.Fatalf("opname selesai: %v", r)
	}
	id2 := o.start(t)["id"].(string)
	o.act(id2, "cancel")
	if r := auditRows(o.e.db, audit.OpnameCancel); len(r) != 1 || !strings.Contains(r[0], "OP-") {
		t.Fatalf("opname batal: %v", r)
	}

	rs := newRetSetup(t, models.PayCash)
	rid := uuid.NewString()
	rs.ret(rid, []obj{rl(rs.itemA, 1, true)}, nil)
	rs.ret(rid, []obj{rl(rs.itemA, 1, true)}, nil) // kirim ulang: satu catatan saja
	if r := auditRows(rs.e.db, audit.ReturnCreate); len(r) != 1 || !strings.Contains(r[0], "1 baris barang") {
		t.Fatalf("retur: %v", r)
	}

	ps := newPOSetup(t)
	po := ps.create(t, ps.items(5, 3000, 2, 20000))
	pid := po["id"].(string)
	ps.act(pid, "order", nil)
	ps.act(pid, "cancel", nil)
	ps.act(pid, "cancel", nil) // sudah batal: ditolak
	if r := auditRows(ps.e.db, audit.POOrder); len(r) != 1 || !strings.Contains(r[0], po["number"].(string)) {
		t.Fatalf("po order: %v", r)
	}
	if r := auditRows(ps.e.db, audit.POCancel); len(r) != 1 {
		t.Fatalf("po cancel: %v", r)
	}
}
