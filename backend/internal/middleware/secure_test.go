package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSecureHeaders(t *testing.T) {
	rec := httptest.NewRecorder()
	SecureHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	h := rec.Header()
	if h.Get("X-Content-Type-Options") != "nosniff" || h.Get("X-Frame-Options") != "DENY" || h.Get("Referrer-Policy") == "" {
		t.Fatalf("header dasar hilang: %v", h)
	}
	if c := h.Get("Content-Security-Policy"); !strings.Contains(c, "default-src 'self'") || !strings.Contains(c, "frame-ancestors 'none'") || strings.Contains(c, "unsafe-eval") {
		t.Fatalf("CSP: %q", c)
	}
}
