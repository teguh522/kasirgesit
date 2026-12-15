package handlers

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"kasirgesit/internal/audit"
	"kasirgesit/internal/models"
)

type platformUsersEnv struct {
	e       *tenantEnv
	pt      string
	cashier models.User
	admin   models.User
	off     models.User
}

func newPlatformUsersEnv(t *testing.T) *platformUsersEnv {
	e := newTenantEnv(t)
	hash, _ := bcrypt.GenerateFromPassword([]byte("1234"), bcrypt.MinCost)
	mk := func(username, name, role string, active bool) models.User {
		u := models.User{TenantID: e.tenA.ID, Username: username, Name: name, Role: role, PasswordHash: string(hash), Active: true}
		if err := e.db.Create(&u).Error; err != nil {
			t.Fatal(err)
		}
		if !active { // Active default true di GORM: set nonaktif lewat update eksplisit
			e.db.Model(&u).Update("active", false)
			u.Active = false
		}
		e.db.Create(&models.UserStore{UserID: u.ID, StoreID: e.storeA.ID})
		return u
	}
	return &platformUsersEnv{
		e: e, pt: e.platformToken(),
		cashier: mk("kasir", "Kasir Satu", models.RoleCashier, true),
		admin:   mk("adm", "Admin Satu", models.RoleAdmin, true),
		off:     mk("lama", "Kasir Lama", models.RoleCashier, false),
	}
}

func (s *platformUsersEnv) reset(tenantID uint, userID, tok string) (int, obj, []byte) {
	c, b := s.e.do("POST", fmt.Sprintf("/api/platform/tenants/%d/users/%s/reset-password", tenantID, userID), tok, nil)
	var o obj
	_ = json.Unmarshal(b, &o)
	return c, o, b
}

func TestPlatformUsers_ActiveCountAndUserList(t *testing.T) {
	s := newPlatformUsersEnv(t)
	c, b := s.e.do("GET", "/api/platform/tenants", s.pt, nil)
	var rows []struct {
		ID              uint `json:"id"`
		UserCount       int  `json:"user_count"`
		ActiveUserCount int  `json:"active_user_count"`
	}
	_ = json.Unmarshal(b, &rows)
	found := false
	for _, r := range rows {
		if r.ID == s.e.tenA.ID {
			found = true
			// owner + kasir + admin aktif, satu kasir nonaktif
			if r.UserCount != 4 || r.ActiveUserCount != 3 {
				t.Fatalf("hitung: semua=%d aktif=%d, want 4 dan 3", r.UserCount, r.ActiveUserCount)
			}
		}
	}
	if c != 200 || !found {
		t.Fatalf("daftar: %d %s", c, b)
	}
	c, b = s.e.do("GET", fmt.Sprintf("/api/platform/tenants/%d", s.e.tenA.ID), s.pt, nil)
	var d struct {
		ActiveUserCount int `json:"active_user_count"`
		Users           []struct {
			ID, Username, Name, Role string
			Active                   bool
		} `json:"users"`
	}
	_ = json.Unmarshal(b, &d)
	if c != 200 || d.ActiveUserCount != 3 || len(d.Users) != 4 {
		t.Fatalf("detail: %d %s", c, b)
	}
	// urut peran: owner, admin, lalu kasir
	if d.Users[0].Role != "owner" || d.Users[1].Role != "admin" || d.Users[2].Role != "cashier" {
		t.Fatalf("urutan peran: %+v", d.Users)
	}
	if strings.Contains(string(b), "password") || strings.Contains(string(b), "$2a$") {
		t.Fatalf("detail membocorkan sandi: %s", b)
	}
}

func TestPlatformUsers_ResetCashierPINAndRevokeSessions(t *testing.T) {
	s := newPlatformUsersEnv(t)
	e := s.e
	old := e.tokenForUser("usaha-a", "kasir", "1234")
	if c, _ := e.do("GET", "/api/products", old, nil); c != 200 {
		t.Fatalf("token lama sebelum reset: %d", c)
	}
	c, o, raw := s.reset(e.tenA.ID, s.cashier.ID, s.pt)
	if c != 200 {
		t.Fatalf("reset: %d %s", c, raw)
	}
	pin, _ := o["password"].(string)
	if !regexp.MustCompile(`^\d{6}$`).MatchString(pin) || o["username"] != "kasir" || o["role"] != "cashier" {
		t.Fatalf("PIN sementara: %v", o)
	}
	// sandi lama tidak berlaku, sandi baru berlaku, token lama dicabut seketika
	if c, _ := e.login("usaha-a", "kasir", "1234"); c != 401 {
		t.Fatalf("sandi lama: %d, want 401", c)
	}
	if c, _ := e.login("usaha-a", "kasir", pin); c != 200 {
		t.Fatalf("sandi baru: %d, want 200", c)
	}
	if c, _ := e.do("GET", "/api/products", old, nil); c != 401 {
		t.Fatalf("token lama setelah reset: %d, want 401", c)
	}
}

func TestPlatformUsers_ResetOwnerAndAdminGetStrongPassword(t *testing.T) {
	s := newPlatformUsersEnv(t)
	e := s.e
	for _, u := range []struct {
		id, username string
		role         string
	}{{e.ownerA.ID, "owner", "owner"}, {s.admin.ID, "adm", "admin"}} {
		c, o, raw := s.reset(e.tenA.ID, u.id, s.pt)
		pw, _ := o["password"].(string)
		if c != 200 || len(pw) != 12 || strings.ContainsAny(pw, "0O1lIo") || o["role"] != u.role {
			t.Fatalf("%s: %d %s", u.role, c, raw)
		}
		if c, _ := e.login("usaha-a", u.username, pw); c != 200 {
			t.Fatalf("%s login dengan sandi baru: %d", u.role, c)
		}
	}
	// dua reset berturut-turut menghasilkan sandi berbeda
	_, a, _ := s.reset(e.tenA.ID, s.admin.ID, s.pt)
	_, b, _ := s.reset(e.tenA.ID, s.admin.ID, s.pt)
	if a["password"] == b["password"] {
		t.Fatal("sandi sementara harus acak")
	}
}

func TestPlatformUsers_ResetGuards(t *testing.T) {
	s := newPlatformUsersEnv(t)
	e := s.e
	// nonaktif 409
	if c, _, _ := s.reset(e.tenA.ID, s.off.ID, s.pt); c != 409 {
		t.Fatalf("nonaktif: %d, want 409", c)
	}
	// pengguna tenant B lewat URL tenant A: 404; pengguna tak ada: 404; id jelek: 404; tenant tak ada: 404
	if c, _, _ := s.reset(e.tenA.ID, e.ownerB.ID, s.pt); c != 404 {
		t.Fatalf("lintas tenant: %d, want 404", c)
	}
	if c, _, _ := s.reset(e.tenA.ID, uuid.NewString(), s.pt); c != 404 {
		t.Fatalf("tak ada: %d", c)
	}
	if c, _, _ := s.reset(e.tenA.ID, "bukan-uuid", s.pt); c != 404 {
		t.Fatalf("id jelek: %d", c)
	}
	if c, _, _ := s.reset(9999, s.cashier.ID, s.pt); c != 404 {
		t.Fatalf("tenant tak ada: %d", c)
	}
	// tanpa token, token tenant, dan token palsu ditolak
	if c, _, _ := s.reset(e.tenA.ID, s.cashier.ID, ""); c != 401 {
		t.Fatalf("tanpa token: %d", c)
	}
	if c, _, _ := s.reset(e.tenA.ID, s.cashier.ID, e.tokenFor("usaha-a")); c != 401 {
		t.Fatalf("token tenant (owner): %d, want 401", c)
	}
	// sandi pengguna B tidak berubah oleh percobaan lintas tenant
	if c, _ := e.login("usaha-b", "owner", "rahasia123"); c != 200 {
		t.Fatalf("owner B terganggu: %d", c)
	}
	// tenant ditangguhkan tetap bisa direset platform
	if c, _ := e.do("PUT", fmt.Sprintf("/api/platform/tenants/%d", e.tenA.ID), s.pt, obj{"name": "Usaha A", "status": "suspended", "max_stores": 3, "max_users": 10}); c != 200 {
		t.Fatalf("tangguhkan: %d", c)
	}
	if c, _, _ := s.reset(e.tenA.ID, s.cashier.ID, s.pt); c != 200 {
		t.Fatalf("reset saat ditangguhkan: %d", c)
	}
}

func TestPlatformUsers_ResetIsAuditedWithoutPassword(t *testing.T) {
	s := newPlatformUsersEnv(t)
	e := s.e
	c, o, raw := s.reset(e.tenA.ID, s.cashier.ID, s.pt)
	if c != 200 {
		t.Fatalf("%d %s", c, raw)
	}
	var rows []models.ActivityLog
	e.db.Where("action = ?", audit.PasswordReset).Find(&rows)
	if len(rows) != 1 {
		t.Fatalf("log: %d baris", len(rows))
	}
	l := rows[0]
	if l.TenantID != e.tenA.ID || l.StoreID != 0 || l.Role != "platform" || l.EntityID != s.cashier.ID ||
		!strings.Contains(l.Summary, "kasir") || !strings.Contains(l.Summary, "Root") {
		t.Fatalf("catatan: %+v", l)
	}
	if strings.Contains(l.Summary, o["password"].(string)) {
		t.Fatal("sandi tidak boleh masuk log aktivitas")
	}
	// owner tenant melihat catatan di daftar log aktivitasnya, tenant lain tidak
	_, b := e.do("GET", "/api/activity-logs?action=auth.password_reset", e.tokenFor("usaha-a"), nil)
	if !strings.Contains(string(b), "auth.password_reset") {
		t.Fatalf("owner tidak melihat log reset: %s", b)
	}
	_, b = e.do("GET", "/api/activity-logs?action=auth.password_reset", e.tokenFor("usaha-b"), nil)
	if strings.Contains(string(b), "auth.password_reset") {
		t.Fatalf("log reset bocor ke tenant lain: %s", b)
	}
}

func TestPlatformUsers_ResponseNotCacheable(t *testing.T) {
	s := newPlatformUsersEnv(t)
	// e.do hanya mengembalikan badan; header dibaca lewat perekam sendiri.
	rec := newRecorderDo(s.e, "POST", fmt.Sprintf("/api/platform/tenants/%d/users/%s/reset-password", s.e.tenA.ID, s.cashier.ID), s.pt)
	if rec.Code != 200 || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("header: %d %q", rec.Code, rec.Header().Get("Cache-Control"))
	}
}

func newRecorderDo(e *tenantEnv, method, path, tok string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	req.RemoteAddr = "10.0.0.1:1234"
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, req)
	return rec
}
