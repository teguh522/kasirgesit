package middleware_test

import (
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
