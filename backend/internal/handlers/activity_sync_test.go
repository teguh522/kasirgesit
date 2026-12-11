package handlers

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"kasirgesit/internal/audit"
	"kasirgesit/internal/models"
)

func TestActivity_LoginRecordedAndLockOnce(t *testing.T) {
	e := newTenantEnv(t)
	// kegagalan biasa tidak dicatat
	for i := 0; i < 4; i++ {
		if s, _ := e.login("usaha-a", "owner", "salah"); s != 401 {
			t.Fatalf("gagal %d: %d", i, s)
		}
	}
	if r := auditRows(e.db, audit.LoginLocked); len(r) != 0 {
		t.Fatalf("belum terkunci: %v", r)
	}
	if r := auditRows(e.db, audit.Login); len(r) != 0 {
		t.Fatalf("login belum berhasil: %v", r)
	}
	// kegagalan ke-5 mengunci dan dicatat sekali; percobaan berikutnya 429 tanpa catatan baru
	e.login("usaha-a", "owner", "salah")
	e.login("usaha-a", "owner", "rahasia123")
	e.login("usaha-a", "owner", "salah")
	if r := auditRows(e.db, audit.LoginLocked); len(r) != 1 || !strings.Contains(r[0], "10.0.0.1") {
		t.Fatalf("kunci: %v", r)
	}
	// pengguna tak dikenal yang terkunci tidak dicatat
	for i := 0; i < 6; i++ {
		e.login("usaha-a", "hantu", "salah")
	}
	if r := auditRows(e.db, audit.LoginLocked); len(r) != 1 {
		t.Fatalf("hantu tidak boleh tercatat: %v", r)
	}
	// login berhasil dicatat (tenant lain, tidak terkunci)
	if s, _ := e.login("usaha-b", "owner", "rahasia123"); s != 200 {
		t.Fatal("login B")
	}
	var rows []models.ActivityLog
	e.db.Where("action = ?", audit.Login).Find(&rows)
	if len(rows) != 1 || rows[0].TenantID != e.tenB.ID || rows[0].StoreID != 0 || rows[0].Role != "owner" || !strings.Contains(rows[0].Summary, "Masuk dari 10.0.0.1") {
		t.Fatalf("login: %+v", rows)
	}
}

type syncResults struct {
	Results []struct{ ID, Status, Error string } `json:"results"`
}

func (e *tenantEnv) syncActivity(tok string, events ...map[string]any) (int, syncResults) {
	e.t.Helper()
	s, b := e.do("POST", "/api/sync/activity", tok, map[string]any{"events": events})
	var r syncResults
	_ = json.Unmarshal(b, &r)
	return s, r
}

func TestSyncActivity_RecordsIdempotentlyAndValidates(t *testing.T) {
	e := newTenantEnv(t)
	hash, _ := bcrypt.GenerateFromPassword([]byte("1234"), bcrypt.MinCost)
	kasir := models.User{TenantID: e.tenA.ID, Username: "kasir", Name: "Kasir Dua", Role: models.RoleCashier, PasswordHash: string(hash), Active: true}
	e.db.Create(&kasir)
	e.db.Create(&models.UserStore{UserID: kasir.ID, StoreID: e.storeA.ID})
	tok := e.tokenForUser("usaha-a", "kasir", "1234")

	ev := func(receipt string) map[string]any {
		return map[string]any{"id": uuid.NewString(), "type": "receipt.reprint", "at": "2026-12-12T14:03:00+07:00", "user_id": kasir.ID, "receipt_no": receipt}
	}
	good := ev("HM01-20261212-0003")
	s, r := e.syncActivity(tok, good)
	if s != 200 || len(r.Results) != 1 || r.Results[0].Status != "created" {
		t.Fatalf("created: %d %+v", s, r)
	}
	// kirim ulang id yang sama: duplicate, tetap satu catatan
	if _, r := e.syncActivity(tok, good); r.Results[0].Status != "duplicate" {
		t.Fatalf("duplicate: %+v", r)
	}
	var rows []models.ActivityLog
	e.db.Where("action = ?", audit.ReceiptReprint).Find(&rows)
	if len(rows) != 1 {
		t.Fatalf("harus satu catatan, dapat %d", len(rows))
	}
	got := rows[0]
	if got.UserID != kasir.ID || got.Role != "cashier" || got.StoreID != e.storeA.ID || got.EntityID != "HM01-20261212-0003" ||
		!strings.Contains(got.Summary, "14.03") || !strings.Contains(got.Summary, "12/12/2026") {
		t.Fatalf("catatan: %+v", got)
	}

	// pelaku berbeda dari pemilik token (perangkat bergantian): diterima, pelaku = pengguna di peristiwa
	owner := e.ownerA
	byOwner := ev("HM01-20261212-0004")
	byOwner["user_id"] = owner.ID
	if _, r := e.syncActivity(tok, byOwner); r.Results[0].Status != "created" {
		t.Fatalf("pelaku lain: %+v", r)
	}
	var o models.ActivityLog
	e.db.First(&o, "entity_id = ?", "HM01-20261212-0004")
	if o.UserID != owner.ID || o.Role != "owner" {
		t.Fatalf("pelaku: %+v", o)
	}

	bad := func(mod func(m map[string]any), want string) {
		m := ev("X-1")
		mod(m)
		_, r := e.syncActivity(tok, m)
		if r.Results[0].Status != "rejected" || !strings.Contains(r.Results[0].Error, want) {
			t.Errorf("%s: %+v", want, r.Results[0])
		}
	}
	bad(func(m map[string]any) { m["id"] = "bukan-uuid" }, "ID peristiwa")
	bad(func(m map[string]any) { m["type"] = "hapus.semua" }, "Jenis peristiwa")
	bad(func(m map[string]any) { m["at"] = "kemarin" }, "Waktu")
	bad(func(m map[string]any) { m["receipt_no"] = "  " }, "Nomor struk")
	bad(func(m map[string]any) { m["receipt_no"] = strings.Repeat("a", 65) }, "Nomor struk")
	bad(func(m map[string]any) { m["user_id"] = e.ownerB.ID }, "Pengguna tidak dikenal") // pengguna tenant lain
	bad(func(m map[string]any) { m["user_id"] = uuid.NewString() }, "Pengguna tidak dikenal")
	bad(func(m map[string]any) { m["user_id"] = "x" }, "Pengguna tidak dikenal")
	e.db.Model(&kasir).Update("active", false) // pengguna nonaktif tidak boleh jadi pelaku (token kasir pun dicabut)
	_, r2 := e.syncActivity(e.tokenFor("usaha-a"), ev("X-2"))
	if r2.Results[0].Status != "rejected" {
		t.Errorf("pelaku nonaktif: %+v", r2.Results[0])
	}

	// batas dan otorisasi
	if s, _ := e.syncActivity(e.tokenFor("usaha-a")); s != 400 {
		t.Errorf("kosong: %d", s)
	}
	many := make([]map[string]any, 101)
	for i := range many {
		many[i] = ev("M")
	}
	if s, _ := e.syncActivity(e.tokenFor("usaha-a"), many...); s != 400 {
		t.Errorf(">100: %d", s)
	}
	if s, _ := e.syncActivity("", ev("A")); s != 401 {
		t.Errorf("tanpa token: %d", s)
	}
}

func TestSyncActivity_VisibleToOwnerOnly(t *testing.T) {
	e := newTenantEnv(t)
	tok := e.tokenFor("usaha-a")
	e.syncActivity(tok, map[string]any{"id": uuid.NewString(), "type": "receipt.reprint", "at": "2026-12-12T10:00:00Z", "user_id": e.ownerA.ID, "receipt_no": "HM01-1"})
	_, p := e.activity(tok, "?action=receipt.reprint")
	if p.Total != 1 || !strings.Contains(p.Items[0].Summary, "HM01-1") || p.Items[0].StoreID != e.storeA.ID {
		t.Fatalf("owner: %+v", p)
	}
	// tenant lain tidak melihatnya
	if _, q := e.activity(e.tokenFor("usaha-b"), "?action=receipt.reprint"); q.Total != 0 {
		t.Fatalf("isolasi: %+v", q)
	}
}
