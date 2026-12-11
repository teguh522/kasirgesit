package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"
)

func (e *tenantEnv) loginFrom(ip, code, user, pass string) *httptest.ResponseRecorder {
	b, _ := json.Marshal(map[string]string{"tenant_code": code, "username": user, "password": pass})
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewReader(b))
	req.RemoteAddr = ip + ":1234"
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, req)
	return rec
}

// Penyerang berganti IP menguras bucket akun, tetapi pemilik dari IP yang pernah berhasil tetap bisa masuk,
// dan akun lain tidak terdampak.
func TestLogin_AccountBucketStopsIPRotationWithoutLockingOwner(t *testing.T) {
	e := newTenantEnv(t)
	if rec := e.loginFrom("10.0.0.1", "usaha-a", "owner", "rahasia123"); rec.Code != 200 {
		t.Fatalf("login awal: %d", rec.Code)
	}
	for i := 0; i < 20; i++ {
		if rec := e.loginFrom(fmt.Sprintf("203.0.113.%d", i+1), "usaha-a", "owner", "tebakan"); rec.Code != 401 {
			t.Fatalf("tebakan %d: %d, want 401", i, rec.Code)
		}
	}
	rec := e.loginFrom("203.0.113.99", "usaha-a", "owner", "tebakan")
	if rec.Code != 429 || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("IP ke-21 harus 429 dengan Retry-After: %d %v", rec.Code, rec.Header())
	}
	// sandi benar dari IP asing pun ditolak selama bucket habis (penyerang tidak bisa menang dengan tebakan beruntung)
	if rec := e.loginFrom("203.0.113.98", "usaha-a", "owner", "rahasia123"); rec.Code != 429 {
		t.Fatalf("IP asing saat bucket habis: %d, want 429", rec.Code)
	}
	if rec := e.loginFrom("10.0.0.1", "usaha-a", "owner", "rahasia123"); rec.Code != 200 {
		t.Fatalf("pemilik dari IP yang dikenal: %d, want 200", rec.Code)
	}
	if rec := e.loginFrom("203.0.113.97", "usaha-b", "owner", "rahasia123"); rec.Code != 200 {
		t.Fatalf("akun lain tidak boleh terdampak: %d", rec.Code)
	}
}

