package middleware_test

import (
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"net/http/httptest"
	"testing"

	"kasirgesit/internal/middleware"
	"kasirgesit/internal/ratelimit"
)

func callFrom(h http.Handler, tok, ip string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	req.RemoteAddr = ip + ":1"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// Dua kasir di satu IP (wifi toko): yang kehabisan bucket tidak mengganggu yang lain.
func TestRateLimitUser_PerUserNotPerIP(t *testing.T) {
	h := middleware.Chain(ok, middleware.Auth(secret), middleware.RateLimitUser(ratelimit.New(2, 0.01)))
	claims := tenantClaims(1, 1)
	a := token(t, claims)
	owners[2] = "kasir-lain"
	b := token(t, tenantClaims(2, 1))
	for i := 0; i < 2; i++ {
		if rec := callFrom(h, a, "10.0.0.1"); rec.Code != 200 {
			t.Fatalf("permintaan %d: %d", i, rec.Code)
		}
	}
	rec := callFrom(h, a, "10.0.0.1")
	if rec.Code != 429 || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("bucket habis: %d %v", rec.Code, rec.Header())
	}
	if rec := callFrom(h, b, "10.0.0.1"); rec.Code != 200 {
		t.Fatalf("pengguna lain di IP yang sama harus lolos: %d", rec.Code)
	}
}

func TestRateLimitUser_Disabled(t *testing.T) {
	h := middleware.Chain(ok, middleware.Auth(secret), middleware.RateLimitUser(ratelimit.New(0, 0)))
	tok := token(t, tenantClaims(1, 1))
	for i := 0; i < 50; i++ {
		if rec := callFrom(h, tok, "10.0.0.1"); rec.Code != 200 {
			t.Fatalf("nonaktif harus meloloskan semua: %d", rec.Code)
		}
	}
}

// Token tanpa exp ditolak (tahap 20), baik token tenant maupun platform.
func TestAuth_RejectsTokenWithoutExpiry(t *testing.T) {
	h := middleware.Chain(ok, middleware.Auth(secret))
	c := tenantClaims(1, 1)
	c.Subject = "u1"
	noExp, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	if code, _ := call(h, noExp); code != 401 {
		t.Fatalf("token tanpa exp: %d, want 401", code)
	}
	if code, _ := call(h, token(t, tenantClaims(1, 1))); code != 200 {
		t.Fatalf("token dengan exp tetap sah: %d", code)
	}
}
