package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"kasirgesit/internal/features"
	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
	"kasirgesit/internal/tenancy"
	"kasirgesit/internal/testutil"
)

var secret = []byte("0123456789abcdef0123456789abcdef0123")

// owners: id owner tiap tenant uji, agar token memakai pengguna nyata (TenantGuard memeriksa pengguna).
var owners = map[uint]string{}

func token(t *testing.T, c middleware.Claims) string {
	t.Helper()
	c.Subject = owners[c.TenantID]
	if c.Subject == "" {
		c.Subject = "bukan-pengguna"
	}
	c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(time.Hour))
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func tenantClaims(tid, sid uint) middleware.Claims {
	return middleware.Claims{
		TenantID: tid, StoreID: sid, Role: models.RoleOwner,
		RegisteredClaims: jwt.RegisteredClaims{Audience: jwt.ClaimStrings{middleware.AudTenant}},
	}
}

func call(h http.Handler, tok string) (int, string) {
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

var ok = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

func TestAuth_RejectsTokensWithoutTenantAudience(t *testing.T) {
	h := middleware.Chain(ok, middleware.Auth(secret))
	if code, _ := call(h, token(t, tenantClaims(1, 1))); code != 200 {
		t.Fatalf("token tenant sah: %d", code)
	}
	old := middleware.Claims{StoreID: 1, Role: models.RoleAdmin} // token sebelum tahap 7: tanpa tid dan aud
	platform := tenantClaims(1, 1)
	platform.Audience = jwt.ClaimStrings{middleware.AudPlatform}
	noTenant := tenantClaims(0, 1)
	noStore := tenantClaims(1, 0)
	for name, c := range map[string]middleware.Claims{"lama": old, "platform": platform, "tanpa tid": noTenant, "tanpa sid": noStore} {
		if code, _ := call(h, token(t, c)); code != 401 {
			t.Errorf("token %s: %d, want 401", name, code)
		}
	}
}

func setup(t *testing.T) (*middleware.TenantGuard, uint, uint, uint, uint) {
	db := testutil.Open(t, true)
	mk := func(code string) (*models.Tenant, *models.Store) {
		tn, st, ow, err := tenancy.CreateTenant(db, tenancy.NewTenant{
			Code: code, Name: code, BusinessType: features.BusinessRetail,
			OwnerUsername: "o", OwnerName: "O", OwnerPassword: "rahasia123", MaxStores: 3, MaxUsers: 5,
		})
		if err != nil {
			t.Fatal(err)
		}
		owners[tn.ID] = ow.ID
		return tn, st
	}
	ta, sa := mk("usaha-a")
	tb, sb := mk("usaha-b")
	g := middleware.NewTenantGuard(db, 0)
	// simpan db lewat closure tes lewat g.DB
	_ = tb
	return g, ta.ID, sa.ID, tb.ID, sb.ID
}

func TestTenantGuard(t *testing.T) {
	g, ta, sa, tb, sb := setup(t)
	h := middleware.Chain(ok, middleware.Auth(secret), g.Middleware)

	if code, _ := call(h, token(t, tenantClaims(ta, sa))); code != 200 {
		t.Fatalf("tenant dan toko cocok: %d", code)
	}
	// Toko milik tenant lain di token: ditolak walau tanda tangan sah.
	if code, _ := call(h, token(t, tenantClaims(ta, sb))); code != 403 {
		t.Fatalf("sid milik tenant lain: %d, want 403", code)
	}
	if code, _ := call(h, token(t, tenantClaims(tb, sa))); code != 403 {
		t.Fatalf("sid milik tenant lain (arah sebaliknya): %d, want 403", code)
	}
	if code, _ := call(h, token(t, tenantClaims(999, sa))); code != 401 {
		t.Fatalf("tenant tidak ada: %d, want 401", code)
	}

	g.DB.Model(&models.Store{}).Where("id = ?", sa).Update("active", false)
	if code, _ := call(h, token(t, tenantClaims(ta, sa))); code != 403 {
		t.Fatalf("toko nonaktif: %d, want 403", code)
	}
	g.DB.Model(&models.Store{}).Where("id = ?", sa).Update("active", true)

	g.DB.Model(&models.Tenant{}).Where("id = ?", ta).Update("status", models.TenantSuspended)
	code, body := call(h, token(t, tenantClaims(ta, sa)))
	if code != 403 || body == "" {
		t.Fatalf("tenant ditangguhkan: %d %s", code, body)
	}
	if code, _ := call(h, token(t, tenantClaims(tb, sb))); code != 200 {
		t.Fatalf("tenant lain tidak ikut ditangguhkan: %d", code)
	}
}

func TestTenantGuard_CacheUntilInvalidated(t *testing.T) {
	g, ta, sa, _, _ := setup(t)
	g.TTL = time.Minute
	h := middleware.Chain(ok, middleware.Auth(secret), g.Middleware)
	tok := token(t, tenantClaims(ta, sa))
	if code, _ := call(h, tok); code != 200 {
		t.Fatal("awal harus 200")
	}
	g.DB.Model(&models.Tenant{}).Where("id = ?", ta).Update("status", models.TenantSuspended)
	if code, _ := call(h, tok); code != 200 {
		t.Fatalf("selama cache berlaku hasil lama dipakai, got %d", code)
	}
	g.Invalidate()
	if code, _ := call(h, tok); code != 403 {
		t.Fatalf("setelah invalidasi harus 403, got %d", code)
	}
}

func TestRequireFeature(t *testing.T) {
	g, ta, sa, tb, sb := setup(t)
	mk := func(key string) http.Handler {
		return middleware.Chain(ok, middleware.Auth(secret), g.Middleware, middleware.RequireFeature(key))
	}
	if code, _ := call(mk(features.ReportsSales), token(t, tenantClaims(ta, sa))); code != 200 {
		t.Fatalf("preset retail menyalakan reports.sales: %d", code)
	}
	if err := tenancy.SetFeatures(g.DB, ta, []string{features.ReportsStock}); err != nil {
		t.Fatal(err)
	}
	if code, body := call(mk(features.ReportsSales), token(t, tenantClaims(ta, sa))); code != 403 || body == "" {
		t.Fatalf("reports.sales dimatikan: %d %s", code, body)
	}
	if code, _ := call(mk(features.ReportsStock), token(t, tenantClaims(ta, sa))); code != 200 {
		t.Fatalf("reports.stock masih aktif: %d", code)
	}
	if code, _ := call(mk(features.ReportsSales), token(t, tenantClaims(tb, sb))); code != 200 {
		t.Fatalf("fitur tenant lain tidak terpengaruh: %d", code)
	}
	// Fitur inti selalu lolos walau tidak tersimpan di database.
	if code, _ := call(mk(features.POSCashier), token(t, tenantClaims(ta, sa))); code != 200 {
		t.Fatalf("fitur inti: %d", code)
	}
	// Tanpa TenantGuard di depannya, fitur modul ditolak (gagal tertutup).
	bare := middleware.Chain(ok, middleware.Auth(secret), middleware.RequireFeature(features.ReportsStock))
	if code, _ := call(bare, token(t, tenantClaims(ta, sa))); code != 403 {
		t.Fatalf("tanpa guard harus 403: %d", code)
	}
}

func TestTenantGuard_UserRevocation(t *testing.T) {
	g, ta, sa, _, _ := setup(t)
	h := middleware.Chain(ok, middleware.Auth(secret), g.Middleware)
	c := tenantClaims(ta, sa)
	if code, _ := call(h, token(t, c)); code != 200 {
		t.Fatal("awal harus 200")
	}
	// versi di token berbeda dari database: ditolak
	c.TokenVersion = 3
	if code, _ := call(h, token(t, c)); code != 401 {
		t.Fatalf("versi beda: %d, want 401", code)
	}
	g.DB.Model(&models.User{}).Where("id = ?", owners[ta]).Update("token_version", 3)
	if code, _ := call(h, token(t, c)); code != 200 {
		t.Fatalf("versi sama: %d, want 200", code)
	}
	// pengguna nonaktif ditolak walau versi cocok
	g.DB.Model(&models.User{}).Where("id = ?", owners[ta]).Update("active", false)
	if code, _ := call(h, token(t, c)); code != 401 {
		t.Fatalf("nonaktif: %d, want 401", code)
	}
}
