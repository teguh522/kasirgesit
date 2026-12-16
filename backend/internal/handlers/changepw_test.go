package handlers

import (
	"encoding/json"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"kasirgesit/internal/models"
)

func (e *tenantEnv) changePw(tok, cur, next string) (int, string) {
	s, b := e.do("POST", "/api/auth/change-password", tok, map[string]string{"current_password": cur, "new_password": next})
	return s, string(b)
}

func TestChangePassword_Flow(t *testing.T) {
	e := newTenantEnv(t)
	tok := e.tokenFor("usaha-a")
	if s, b := e.changePw(tok, "rahasia123", "baru-rahasia-456"); s != 200 {
		t.Fatalf("ganti sandi: %d %s", s, b)
	}
	if s, _ := e.login("usaha-a", "owner", "rahasia123"); s != 401 {
		t.Fatalf("sandi lama harus ditolak, dapat %d", s)
	}
	if s, _ := e.login("usaha-a", "owner", "baru-rahasia-456"); s != 200 {
		t.Fatalf("sandi baru harus bisa masuk, dapat %d", s)
	}
	// token lama dicabut (tahap 16)
	if s, _ := e.do("GET", "/api/me", tok, nil); s != 401 {
		t.Fatalf("token lama harus 401, dapat %d", s)
	}
	// tenant lain tidak terpengaruh
	if s, _ := e.login("usaha-b", "owner", "rahasia123"); s != 200 {
		t.Fatalf("tenant B terpengaruh: %d", s)
	}
}

func TestChangePassword_Validation(t *testing.T) {
	e := newTenantEnv(t)
	tok := e.tokenFor("usaha-a")
	cases := []struct {
		name      string
		cur, next string
		status    int
		msg       string
	}{
		{"sandi lama salah", "salah", "baru-rahasia-456", 401, "Sandi saat ini salah"},
		{"terlalu pendek", "rahasia123", "pendek", 422, "minimal 8"},
		{"sama dengan lama", "rahasia123", "rahasia123", 422, "harus berbeda"},
		{"terlalu panjang", "rahasia123", strings.Repeat("a", 73), 422, "terlalu panjang"},
	}
	for _, c := range cases {
		s, b := e.changePw(tok, c.cur, c.next)
		if s != c.status || !strings.Contains(b, c.msg) {
			t.Errorf("%s: %d %s", c.name, s, b)
		}
	}
	if s, _ := e.login("usaha-a", "owner", "rahasia123"); s != 200 {
		t.Fatalf("sandi tidak boleh berubah setelah gagal: %d", s)
	}
	if s, _ := e.do("POST", "/api/auth/change-password", "", map[string]string{}); s != 401 {
		t.Fatalf("tanpa token: %d", s)
	}
}

func TestChangePassword_CashierPIN(t *testing.T) {
	e := newTenantEnv(t)
	hash, _ := bcrypt.GenerateFromPassword([]byte("1234"), bcrypt.MinCost)
	kasir := models.User{TenantID: e.tenA.ID, Username: "kasir", Name: "K", Role: models.RoleCashier, PasswordHash: string(hash), Active: true}
	e.db.Create(&kasir)
	e.db.Create(&models.UserStore{UserID: kasir.ID, StoreID: e.storeA.ID})
	tok := e.tokenForUser("usaha-a", "kasir", "1234")
	if s, b := e.changePw(tok, "1234", "12345"); s != 422 || !strings.Contains(b, "PIN baru minimal 6") {
		t.Fatalf("PIN pendek: %d %s", s, b)
	}
	if s, b := e.changePw(tok, "1234", "567890"); s != 200 {
		t.Fatalf("PIN baru: %d %s", s, b)
	}
	if s, _ := e.login("usaha-a", "kasir", "567890"); s != 200 {
		t.Fatalf("login PIN baru: %d", s)
	}
}

func TestChangePassword_RateLimited(t *testing.T) {
	e := newTenantEnv(t)
	tok := e.tokenFor("usaha-a")
	for i := 0; i < 5; i++ {
		if s, _ := e.changePw(tok, "salah", "baru-rahasia-456"); s != 401 {
			t.Fatalf("percobaan %d: %d", i, s)
		}
	}
	// percobaan ke-6 diblokir, bahkan dengan sandi lama yang benar
	if s, _ := e.changePw(tok, "rahasia123", "baru-rahasia-456"); s != 429 {
		t.Fatalf("harus 429, dapat %d", s)
	}
	// login tidak ikut terkunci (kunci terpisah)
	if s, _ := e.login("usaha-a", "owner", "rahasia123"); s != 200 {
		t.Fatalf("login ikut terkunci: %d", s)
	}
}

func tokenIn(body string) string {
	var out struct{ Token string }
	_ = json.Unmarshal([]byte(body), &out)
	return out.Token
}
