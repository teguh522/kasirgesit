package handlers

import (
	"net/http/httptest"
	"testing"
)

func TestClientIP(t *testing.T) {
	r := httptest.NewRequest("POST", "/api/auth/login", nil)
	r.RemoteAddr = "172.18.0.5:44321"
	r.Header.Set("X-Forwarded-For", "6.6.6.6, 203.0.113.9")

	if got := clientIP(r, false); got != "172.18.0.5" {
		t.Fatalf("tanpa proxy tepercaya header harus diabaikan: %q", got)
	}
	if got := clientIP(r, true); got != "203.0.113.9" {
		t.Fatalf("pakai entri terakhir (dari proxy kita), bukan yang bisa dipalsukan klien: %q", got)
	}
	r.Header.Del("X-Forwarded-For")
	if got := clientIP(r, true); got != "172.18.0.5" {
		t.Fatalf("tanpa header, kembali ke RemoteAddr: %q", got)
	}
	r.RemoteAddr = "[::1]:5000"
	if got := clientIP(r, false); got != "[::1]" {
		t.Fatalf("%q", got)
	}
}
