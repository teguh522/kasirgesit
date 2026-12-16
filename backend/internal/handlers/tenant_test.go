package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"kasirgesit/internal/features"
	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
	"kasirgesit/internal/tenancy"
	"kasirgesit/internal/testutil"
)

// tenantEnv: dua tenant, masing-masing satu toko, dengan owner berkata sandi sungguhan.
type tenantEnv struct {
	t      *testing.T
	db     *gorm.DB
	mux    *http.ServeMux
	guard  *middleware.TenantGuard
	tenA   *models.Tenant
	tenB   *models.Tenant
	storeA *models.Store
	storeB *models.Store
	ownerA *models.User
	ownerB *models.User
	prodA  models.Product
	prodB  models.Product
}

func newTenantEnv(t *testing.T) *tenantEnv {
	t.Helper()
	db := testutil.Open(t, true)
	e := &tenantEnv{t: t, db: db}
	mk := func(code string) (*models.Tenant, *models.Store, *models.User) {
		tn, st, ow, err := tenancy.CreateTenant(db, tenancy.NewTenant{
			Code: code, Name: "Usaha " + code, BusinessType: features.BusinessRetail,
			OwnerUsername: "owner", OwnerName: "Owner " + code, OwnerPassword: "rahasia123", MaxStores: 3, MaxUsers: 10,
		})
		if err != nil {
			t.Fatal(err)
		}
		return tn, st, ow
	}
	e.tenA, e.storeA, e.ownerA = mk("usaha-a")
	e.tenB, e.storeB, e.ownerB = mk("usaha-b")
	e.prodA = models.Product{StoreID: e.storeA.ID, Barcode: "111", Name: "Kopi A", SellPrice: 1000, Active: true}
	e.prodB = models.Product{StoreID: e.storeB.ID, Barcode: "111", Name: "Kopi B", SellPrice: 2000, Active: true}
	db.Create(&e.prodA)
	db.Create(&e.prodB)

	auth := NewAuth(db, secret)
	products, users, store, reports := &Product{DB: db}, &User{DB: db}, &Store{DB: db}, &Report{DB: db}
	e.guard = middleware.NewTenantGuard(db, 0)
	auth.OnRevoke = e.guard.Invalidate
	users.OnRevoke = e.guard.Invalidate
	authed, tenant := middleware.Auth(secret), e.guard.Middleware
	owner := middleware.RequireRole(models.RoleOwner)
	admin := middleware.RequireRole(models.RoleOwner, models.RoleAdmin)
	staff := middleware.RequireRole(models.RoleOwner, models.RoleAdmin, models.RoleCashier)

	e.mux = http.NewServeMux()
	h := func(p string, f http.HandlerFunc, mws ...middleware.Func) {
		e.mux.Handle(p, middleware.Chain(f, mws...))
	}
	h("POST /api/auth/login", auth.Login)
	h("POST /api/auth/switch-store", auth.SwitchStore, authed)
	act := &Activity{DB: db, RetentionDays: 183}
	h("GET /api/activity-logs", act.List, authed, tenant, owner)
	h("GET /api/activity-logs/export", act.Export, authed, tenant, owner)
	h("POST /api/auth/change-password", auth.ChangePassword, authed, tenant)
	h("POST /api/auth/logout-all", auth.LogoutAll, authed, tenant)
	h("POST /api/sync/activity", (&Sync{DB: db}).Activity, authed, tenant, staff)
	h("GET /api/me", auth.Me, authed, tenant)
	h("GET /api/store", store.Get, authed, tenant, staff)
	h("GET /api/products", products.List, authed, tenant, staff)
	h("GET /api/products/{id}", products.Get, authed, tenant, staff)
	h("PUT /api/products/{id}", products.Update, authed, tenant, admin)
	h("POST /api/products/{id}/restock", products.Restock, authed, tenant, admin, middleware.RequireFeature(features.InventoryRestock))
	h("GET /api/reports/daily", reports.Daily, authed, tenant, admin, middleware.RequireFeature(features.ReportsSales))
	h("GET /api/users", users.List, authed, tenant, owner)
	h("POST /api/users", users.Create, authed, tenant, owner)
	h("PUT /api/users/{id}", users.Update, authed, tenant, owner)
	stores := &Stores{DB: db}
	h("GET /api/stores", stores.List, authed, tenant, owner)
	h("POST /api/stores", stores.Create, authed, tenant, owner)
	h("PUT /api/stores/{id}", stores.Update, authed, tenant, owner)
	wos, wom := &Writeoffs{DB: db}, middleware.RequireFeature(features.InventoryWriteoff)
	h("POST /api/sync/writeoffs", wos.Report, authed, tenant, staff, wom)
	h("GET /api/writeoffs", wos.List, authed, tenant, admin, wom)
	h("POST /api/writeoffs", wos.Create, authed, tenant, admin, wom)
	h("POST /api/writeoffs/{id}/approve", wos.Approve, authed, tenant, admin, wom)
	h("POST /api/writeoffs/{id}/reject", wos.Reject, authed, tenant, admin, wom)
	sup, pos, srs := &Suppliers{DB: db}, &PurchaseOrders{DB: db}, &SupplierReturns{DB: db}
	h("GET /api/supplier-returns", srs.List, authed, tenant, admin, middleware.RequireFeature(features.Purchasing))
	h("POST /api/supplier-returns", srs.Create, authed, tenant, admin, middleware.RequireFeature(features.Purchasing))
	h("GET /api/supplier-returns/{id}", srs.Get, authed, tenant, admin, middleware.RequireFeature(features.Purchasing))
	pur := middleware.RequireFeature(features.Purchasing)
	h("GET /api/suppliers", sup.List, authed, tenant, admin, pur)
	h("POST /api/suppliers", sup.Create, authed, tenant, admin, pur)
	h("PUT /api/suppliers/{id}", sup.Update, authed, tenant, admin, pur)
	h("DELETE /api/suppliers/{id}", sup.Delete, authed, tenant, admin, pur)
	h("GET /api/purchase-orders", pos.List, authed, tenant, admin, pur)
	h("POST /api/purchase-orders", pos.Create, authed, tenant, admin, pur)
	h("GET /api/purchase-orders/{id}", pos.Get, authed, tenant, admin, pur)
	h("PUT /api/purchase-orders/{id}", pos.Update, authed, tenant, admin, pur)
	h("POST /api/purchase-orders/{id}/order", pos.Order, authed, tenant, admin, pur)
	h("POST /api/purchase-orders/{id}/receive", pos.Receive, authed, tenant, admin, pur)
	h("POST /api/purchase-orders/{id}/close", pos.Close, authed, tenant, admin, pur)
	h("POST /api/purchase-orders/{id}/cancel", pos.Cancel, authed, tenant, admin, pur)
	ops, opm := &StockOpnames{DB: db}, middleware.RequireFeature(features.InventoryOpname)
	h("GET /api/stock-opnames", ops.List, authed, tenant, admin, opm)
	h("POST /api/stock-opnames", ops.Create, authed, tenant, admin, opm)
	h("GET /api/stock-opnames/{id}", ops.Get, authed, tenant, admin, opm)
	h("PUT /api/stock-opnames/{id}/items", ops.SaveItems, authed, tenant, admin, opm)
	h("DELETE /api/stock-opnames/{id}/items/{product_id}", ops.DeleteItem, authed, tenant, admin, opm)
	h("POST /api/stock-opnames/{id}/complete", ops.Complete, authed, tenant, admin, opm)
	h("POST /api/stock-opnames/{id}/cancel", ops.Cancel, authed, tenant, admin, opm)
	h("GET /api/reports/stock", reports.Stock, authed, tenant, admin, middleware.RequireFeature(features.ReportsStock))
	rets, rf := &Returns{DB: db}, middleware.RequireFeature(features.SalesReturns)
	h("GET /api/sales", rets.SalesList, authed, tenant, admin, rf)
	h("GET /api/sales/{id}", rets.SaleGet, authed, tenant, admin, rf)
	h("POST /api/sales/{id}/returns", rets.Create, authed, tenant, admin, rf)
	h("GET /api/returns", rets.List, authed, tenant, admin, rf)
	h("GET /api/returns/{id}", rets.Get, authed, tenant, admin, rf)
	h("GET /api/shifts/open", rets.OpenShifts, authed, tenant, admin, rf)
	platform := NewPlatform(db, secret)
	platform.OnChange = e.guard.Invalidate
	pAuth := middleware.PlatformAuth(secret, db)
	h("POST /api/platform/auth/login", platform.Login)
	h("GET /api/platform/features", platform.Features, pAuth)
	h("GET /api/platform/tenants", platform.ListTenants, pAuth)
	h("POST /api/platform/tenants", platform.CreateTenant, pAuth)
	h("GET /api/platform/tenants/{id}", platform.GetTenant, pAuth)
	h("PUT /api/platform/tenants/{id}", platform.UpdateTenant, pAuth)
	h("PUT /api/platform/tenants/{id}/features", platform.SetTenantFeatures, pAuth)
	h("POST /api/platform/tenants/{id}/users/{user_id}/reset-password", platform.ResetUserPassword, pAuth)
	return e
}

func (e *tenantEnv) do(method, path, tok string, body any) (int, []byte) {
	e.t.Helper()
	var rd *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	} else {
		rd = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, rd)
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	req.RemoteAddr = "10.0.0.1:1234"
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

func (e *tenantEnv) login(code, user, pass string) (int, []byte) {
	return e.do("POST", "/api/auth/login", "", map[string]string{"tenant_code": code, "username": user, "password": pass})
}

func (e *tenantEnv) tokenFor(code string) string {
	e.t.Helper()
	status, body := e.login(code, "owner", "rahasia123")
	if status != 200 {
		e.t.Fatalf("login %s: %d %s", code, status, body)
	}
	var out struct{ Token string }
	_ = json.Unmarshal(body, &out)
	return out.Token
}

func TestLogin_ReturnsTenantSession(t *testing.T) {
	e := newTenantEnv(t)
	status, body := e.login("  USAHA-A ", "Owner", "rahasia123") // kode dan username tak peka huruf besar
	if status != 200 {
		t.Fatalf("%d %s", status, body)
	}
	var out struct {
		Token  string `json:"token"`
		User   map[string]any
		Tenant struct {
			ID           uint
			Code         string
			BusinessType string `json:"business_type"`
		}
		Stores        []struct{ ID uint }
		ActiveStoreID uint     `json:"active_store_id"`
		Features      []string `json:"features"`
	}
	_ = json.Unmarshal(body, &out)
	if out.Token == "" || out.Tenant.ID != e.tenA.ID || out.Tenant.Code != "usaha-a" || out.Tenant.BusinessType != "retail" {
		t.Fatalf("sesi: %s", body)
	}
	if len(out.Stores) != 1 || out.Stores[0].ID != e.storeA.ID || out.ActiveStoreID != e.storeA.ID {
		t.Fatalf("toko: %s", body)
	}
	if !slices.Equal(out.Features, features.Preset(features.BusinessRetail)) {
		t.Fatalf("fitur: %v", out.Features)
	}
	if _, has := out.User["password_hash"]; has || out.User["role"] != "owner" {
		t.Fatalf("user: %v", out.User)
	}
	// Token bisa dipakai di endpoint tenant, dan /me mengembalikan bentuk sesi yang sama tanpa token baru.
	status, body = e.do("GET", "/api/me", out.Token, nil)
	var me struct {
		Token         string `json:"token"`
		ActiveStoreID uint   `json:"active_store_id"`
	}
	_ = json.Unmarshal(body, &me)
	if status != 200 || me.Token != "" || me.ActiveStoreID != e.storeA.ID {
		t.Fatalf("/me: %d %s", status, body)
	}
}

func TestLogin_FailuresLookAlike(t *testing.T) {
	e := newTenantEnv(t)
	s1, b1 := e.login("usaha-a", "owner", "salah-total")
	s2, b2 := e.login("tidak-ada", "owner", "rahasia123")
	s3, b3 := e.login("usaha-a", "hantu", "rahasia123")
	s4, b4 := e.login("usaha-b", "owner", "salah-total")
	if s1 != 401 || s2 != 401 || s3 != 401 || s4 != 401 {
		t.Fatalf("status: %d %d %d %d", s1, s2, s3, s4)
	}
	if !bytes.Equal(b1, b2) || !bytes.Equal(b1, b3) || !bytes.Equal(b1, b4) {
		t.Fatalf("pesan harus sama agar kode usaha tidak bocor:\n%s\n%s\n%s", b1, b2, b3)
	}
	// Pengguna tenant A tidak bisa masuk lewat kode usaha tenant B.
	e.db.Create(&models.User{TenantID: e.tenA.ID, Username: "khusus-a", Name: "A", Role: models.RoleOwner, PasswordHash: "x", Active: true})
	if s, _ := e.login("usaha-b", "khusus-a", "x"); s != 401 {
		t.Fatalf("username milik tenant lain: %d", s)
	}
	if s, _ := e.do("POST", "/api/auth/login", "", map[string]string{"username": "owner", "password": "rahasia123"}); s != 400 {
		t.Fatalf("tanpa kode usaha: %d, want 400", s)
	}
}

func TestLogin_SuspendedTenantAndStoreAccess(t *testing.T) {
	e := newTenantEnv(t)
	e.db.Model(&models.Tenant{}).Where("id = ?", e.tenA.ID).Update("status", models.TenantSuspended)
	if s, _ := e.login("usaha-a", "owner", "rahasia123"); s != 403 {
		t.Fatalf("ditangguhkan: %d, want 403", s)
	}
	// Sandi salah di tenant yang ditangguhkan tetap 401 (status tenant tidak bocor ke penebak).
	if s, _ := e.login("usaha-a", "owner", "salah"); s != 401 {
		t.Fatalf("sandi salah: %d, want 401", s)
	}

	// Kasir sah tanpa akses toko apa pun (user_stores kosong) tidak bisa masuk.
	hash, _ := bcrypt.GenerateFromPassword([]byte("1234"), bcrypt.MinCost)
	kasir := models.User{TenantID: e.tenB.ID, Username: "kasir", Name: "K", Role: models.RoleCashier, PasswordHash: string(hash), Active: true}
	e.db.Create(&kasir)
	if s, body := e.login("usaha-b", "kasir", "1234"); s != 403 {
		t.Fatalf("tanpa toko: %d %s, want 403", s, body)
	}
	// Setelah diberi akses toko, ia bisa masuk dan hanya melihat toko itu.
	e.db.Create(&models.UserStore{UserID: kasir.ID, StoreID: e.storeB.ID})
	if s, body := e.login("usaha-b", "kasir", "1234"); s != 200 {
		t.Fatalf("dengan toko: %d %s", s, body)
	}
	// Toko dinonaktifkan: kembali tidak bisa masuk.
	e.db.Model(&models.Store{}).Where("id = ?", e.storeB.ID).Update("active", false)
	if s, _ := e.login("usaha-b", "kasir", "1234"); s != 403 {
		t.Fatalf("toko nonaktif: %d, want 403", s)
	}
}

func TestLogin_RateLimitedPerTenantAndUser(t *testing.T) {
	e := newTenantEnv(t)
	for i := 0; i < 5; i++ {
		e.login("usaha-a", "owner", "salah")
	}
	if s, _ := e.login("usaha-a", "owner", "rahasia123"); s != 429 {
		t.Fatalf("setelah 5 gagal: %d, want 429", s)
	}
	if s, _ := e.login("usaha-b", "owner", "rahasia123"); s != 200 {
		t.Fatalf("tenant lain dengan username sama tidak boleh ikut terkunci: %d", s)
	}
}

func TestIsolation_TenantACannotTouchTenantB(t *testing.T) {
	e := newTenantEnv(t)
	tokA := e.tokenFor("usaha-a")

	if s, _ := e.do("GET", "/api/products/"+e.prodB.ID, tokA, nil); s != 404 {
		t.Fatalf("baca produk tenant B: %d, want 404", s)
	}
	if s, _ := e.do("PUT", "/api/products/"+e.prodB.ID, tokA, map[string]any{"barcode": "111", "name": "dibajak", "sell_price": 1}); s != 404 {
		t.Fatalf("ubah produk tenant B: %d, want 404", s)
	}
	_, body := e.do("GET", "/api/products", tokA, nil)
	var list []models.Product
	_ = json.Unmarshal(body, &list)
	if len(list) != 1 || list[0].ID != e.prodA.ID {
		t.Fatalf("daftar produk bocor: %s", body)
	}
	var pb models.Product
	e.db.First(&pb, "id = ?", e.prodB.ID)
	if pb.Name != "Kopi B" {
		t.Fatalf("produk tenant B berubah: %+v", pb)
	}

	_, body = e.do("GET", "/api/users", tokA, nil)
	var us []models.User
	_ = json.Unmarshal(body, &us)
	if len(us) != 1 || us[0].ID != e.ownerA.ID {
		t.Fatalf("daftar pengguna bocor: %s", body)
	}
	if s, _ := e.do("PUT", "/api/users/"+e.ownerB.ID, tokA, map[string]any{"username": "owner", "name": "x", "role": "owner", "active": false}); s != 404 {
		t.Fatalf("ubah pengguna tenant B: %d, want 404", s)
	}
	_, body = e.do("GET", "/api/store", tokA, nil)
	var st models.Store
	_ = json.Unmarshal(body, &st)
	if st.ID != e.storeA.ID {
		t.Fatalf("profil toko: %s", body)
	}
}

func TestIsolation_ForgedStoreClaimRejected(t *testing.T) {
	e := newTenantEnv(t)
	// Token bertanda tangan sah, tetapi sid milik tenant B sementara tid = A.
	forged := (&Auth{Secret: secret}).mustToken(t, e.ownerA, e.storeB.ID)
	for _, p := range []string{"/api/products", "/api/me", "/api/store"} {
		if s, _ := e.do("GET", p, forged, nil); s != 403 {
			t.Errorf("%s dengan sid tenant lain: %d, want 403", p, s)
		}
	}
}

func (a *Auth) mustToken(t *testing.T, u *models.User, storeID uint) string {
	t.Helper()
	tok, err := a.issueToken(u, storeID)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func TestFeatureGating_ServerRejectsDisabledModules(t *testing.T) {
	e := newTenantEnv(t)
	tokA, tokB := e.tokenFor("usaha-a"), e.tokenFor("usaha-b")
	if s, _ := e.do("GET", "/api/reports/daily?date=2026-12-10", tokA, nil); s != 200 {
		t.Fatalf("laporan aktif lewat preset: %d", s)
	}
	if err := tenancy.SetFeatures(e.db, e.tenA.ID, []string{features.ReportsStock}); err != nil {
		t.Fatal(err)
	}
	if s, body := e.do("GET", "/api/reports/daily?date=2026-12-10", tokA, nil); s != 403 {
		t.Fatalf("laporan dimatikan: %d %s", s, body)
	}
	if s, _ := e.do("POST", "/api/products/"+e.prodA.ID+"/restock", tokA, map[string]any{"qty": 5}); s != 403 {
		t.Fatalf("barang masuk dimatikan: %d", s)
	}
	if s, _ := e.do("GET", "/api/reports/daily?date=2026-12-10", tokB, nil); s != 200 {
		t.Fatalf("tenant B tidak terpengaruh: %d", s)
	}
	// /me melaporkan fitur terbaru agar klien menyembunyikan menu.
	_, body := e.do("GET", "/api/me", tokA, nil)
	var me struct{ Features []string }
	_ = json.Unmarshal(body, &me)
	if !slices.Equal(me.Features, []string{features.ReportsStock}) {
		t.Fatalf("fitur di /me: %v", me.Features)
	}
}

func TestSuspendedTenantBlockedEverywhere(t *testing.T) {
	e := newTenantEnv(t)
	tokA := e.tokenFor("usaha-a")
	e.db.Model(&models.Tenant{}).Where("id = ?", e.tenA.ID).Update("status", models.TenantSuspended)
	for _, p := range []string{"/api/products", "/api/me", "/api/users"} {
		if s, _ := e.do("GET", p, tokA, nil); s != 403 {
			t.Errorf("%s: %d, want 403", p, s)
		}
	}
}

func TestUsers_OwnerOnlyAndAccessRows(t *testing.T) {
	e := newTenantEnv(t)
	tokA := e.tokenFor("usaha-a")

	s, body := e.do("POST", "/api/users", tokA, map[string]any{"username": "Sari", "name": "Sari", "role": "cashier", "password": "123456", "store_ids": []uint{e.storeA.ID}})
	if s != 201 {
		t.Fatalf("buat kasir: %d %s", s, body)
	}
	var kasir models.User
	_ = json.Unmarshal(body, &kasir)
	if kasir.TenantID != e.tenA.ID || kasir.Username != "sari" {
		t.Fatalf("kasir: %+v", kasir)
	}
	var access []uint
	e.db.Model(&models.UserStore{}).Where("user_id = ?", kasir.ID).Pluck("store_id", &access)
	if !slices.Equal(access, []uint{e.storeA.ID}) {
		t.Fatalf("akses toko kasir: %v", access)
	}
	// Username boleh sama di tenant lain.
	tokB := e.tokenFor("usaha-b")
	if s, body := e.do("POST", "/api/users", tokB, map[string]any{"username": "sari", "name": "Sari B", "role": "cashier", "password": "123456", "store_ids": []uint{e.storeB.ID}}); s != 201 {
		t.Fatalf("username sama di tenant lain: %d %s", s, body)
	}
	// Username kembar dalam satu tenant ditolak.
	if s, _ := e.do("POST", "/api/users", tokA, map[string]any{"username": "sari", "name": "Dua", "role": "cashier", "password": "123456", "store_ids": []uint{e.storeA.ID}}); s != 409 {
		t.Fatalf("username kembar: %d, want 409", s)
	}
	// Owner tidak bisa dibuat atau diturunkan lewat endpoint ini.
	if s, _ := e.do("POST", "/api/users", tokA, map[string]any{"username": "o2", "name": "O2", "role": "owner", "password": "rahasia123", "store_ids": []uint{e.storeA.ID}}); s != 422 {
		t.Fatalf("buat owner: %d, want 422", s)
	}
	if s, _ := e.do("PUT", "/api/users/"+e.ownerA.ID, tokA, map[string]any{"username": "owner", "name": "x", "role": "admin"}); s != 409 {
		t.Fatalf("turunkan owner: %d, want 409", s)
	}
	if s, _ := e.do("PUT", "/api/users/"+e.ownerA.ID, tokA, map[string]any{"username": "owner", "name": "x", "role": "owner", "active": false}); s != 409 {
		t.Fatalf("nonaktifkan owner terakhir: %d, want 409", s)
	}
	// Admin dan kasir tidak boleh mengelola pengguna.
	admin := models.User{TenantID: e.tenA.ID, Username: "adm", Name: "Adm", Role: models.RoleAdmin, PasswordHash: "x", Active: true}
	e.db.Create(&admin)
	e.db.Create(&models.UserStore{UserID: admin.ID, StoreID: e.storeA.ID})
	admTok := (&Auth{Secret: secret}).mustToken(t, &admin, e.storeA.ID)
	if s, _ := e.do("GET", "/api/users", admTok, nil); s != 403 {
		t.Fatalf("admin melihat pengguna: %d, want 403", s)
	}
	if s, _ := e.do("GET", "/api/products", admTok, nil); s != 200 {
		t.Fatalf("admin tetap bisa produk: %d", s)
	}
}

func TestSwitchStore(t *testing.T) {
	e := newTenantEnv(t)
	tokA := e.tokenFor("usaha-a")
	s2 := models.Store{TenantID: e.tenA.ID, Name: "Cabang", Active: true}
	e.db.Create(&s2)

	// Owner berpindah ke cabang: token baru memuat sid baru dan /me mengikutinya.
	status, body := e.do("POST", "/api/auth/switch-store", tokA, map[string]any{"store_id": s2.ID})
	var out struct {
		Token         string `json:"token"`
		ActiveStoreID uint   `json:"active_store_id"`
		Stores        []struct{ ID uint }
	}
	_ = json.Unmarshal(body, &out)
	if status != 200 || out.ActiveStoreID != s2.ID || out.Token == "" || len(out.Stores) != 2 {
		t.Fatalf("pindah toko: %d %s", status, body)
	}
	if s, _ := e.do("GET", "/api/me", out.Token, nil); s != 200 {
		t.Fatalf("token baru: %d", s)
	}
	_, body = e.do("GET", "/api/store", out.Token, nil)
	var st models.Store
	_ = json.Unmarshal(body, &st)
	if st.ID != s2.ID {
		t.Fatalf("profil toko setelah pindah: %s", body)
	}

	// Toko tenant lain: 404 (keberadaannya tidak dibocorkan). Toko tidak ada: 404.
	for _, id := range []uint{e.storeB.ID, 9999} {
		if s, _ := e.do("POST", "/api/auth/switch-store", tokA, map[string]any{"store_id": id}); s != 404 {
			t.Errorf("toko %d: %d, want 404", id, s)
		}
	}
	// Toko nonaktif: 403.
	e.db.Model(&models.Store{}).Where("id = ?", s2.ID).Update("active", false)
	if s, _ := e.do("POST", "/api/auth/switch-store", tokA, map[string]any{"store_id": s2.ID}); s != 403 {
		t.Fatalf("toko nonaktif: %d, want 403", s)
	}
	e.db.Model(&models.Store{}).Where("id = ?", s2.ID).Update("active", true)

	// Kasir hanya boleh pindah ke toko yang ada di user_stores.
	hash, _ := bcrypt.GenerateFromPassword([]byte("1234"), bcrypt.MinCost)
	k := models.User{TenantID: e.tenA.ID, Username: "kasir", Name: "K", Role: models.RoleCashier, PasswordHash: string(hash), Active: true}
	e.db.Create(&k)
	e.db.Create(&models.UserStore{UserID: k.ID, StoreID: e.storeA.ID})
	kTok := (&Auth{Secret: secret}).mustToken(t, &k, e.storeA.ID)
	if s, _ := e.do("POST", "/api/auth/switch-store", kTok, map[string]any{"store_id": s2.ID}); s != 403 {
		t.Fatalf("kasir ke toko tanpa akses: %d, want 403", s)
	}
	e.db.Create(&models.UserStore{UserID: k.ID, StoreID: s2.ID})
	if s, _ := e.do("POST", "/api/auth/switch-store", kTok, map[string]any{"store_id": s2.ID}); s != 200 {
		t.Fatalf("kasir ke toko yang diizinkan: %d, want 200", s)
	}

	// Tenant ditangguhkan: tidak bisa berpindah; tanpa token: 401.
	e.db.Model(&models.Tenant{}).Where("id = ?", e.tenA.ID).Update("status", models.TenantSuspended)
	if s, _ := e.do("POST", "/api/auth/switch-store", tokA, map[string]any{"store_id": e.storeA.ID}); s != 403 {
		t.Fatalf("tenant ditangguhkan: %d, want 403", s)
	}
	if s, _ := e.do("POST", "/api/auth/switch-store", "", map[string]any{"store_id": 1}); s != 401 {
		t.Fatalf("tanpa token: %d, want 401", s)
	}
}

func TestStores_CRUDAndLimit(t *testing.T) {
	e := newTenantEnv(t) // MaxStores 3
	tok := e.tokenFor("usaha-a")
	for _, n := range []string{"Cabang 1", "Cabang 2"} {
		if s, b := e.do("POST", "/api/stores", tok, map[string]any{"name": n}); s != 201 {
			t.Fatalf("buat %s: %d %s", n, s, b)
		}
	}
	if s, _ := e.do("POST", "/api/stores", tok, map[string]any{"name": "Cabang 3"}); s != 409 {
		t.Fatalf("lewat batas: %d, want 409", s)
	}
	if s, _ := e.do("POST", "/api/stores", tok, map[string]any{"name": " "}); s != 422 {
		t.Fatalf("nama kosong: %d, want 422", s)
	}
	_, b := e.do("GET", "/api/stores", tok, nil)
	var list []models.Store
	_ = json.Unmarshal(b, &list)
	if len(list) != 3 {
		t.Fatalf("daftar: %s", b)
	}
	// Tenant lain tidak terlihat dan tidak bisa diubah (404).
	if s, _ := e.do("PUT", "/api/stores/"+itoa(e.storeB.ID), tok, map[string]any{"name": "x"}); s != 404 {
		t.Fatalf("ubah toko tenant lain: %d, want 404", s)
	}
	// Nonaktifkan satu: slot batas kembali; mengaktifkan lagi saat penuh ditolak.
	id := itoa(list[2].ID)
	if s, b := e.do("PUT", "/api/stores/"+id, tok, map[string]any{"name": "Cabang 2", "active": false}); s != 200 {
		t.Fatalf("nonaktifkan: %d %s", s, b)
	}
	if s, _ := e.do("POST", "/api/stores", tok, map[string]any{"name": "Pengganti"}); s != 201 {
		t.Fatalf("buat setelah nonaktif: %d, want 201", s)
	}
	if s, _ := e.do("PUT", "/api/stores/"+id, tok, map[string]any{"name": "Cabang 2", "active": true}); s != 409 {
		t.Fatalf("aktifkan saat penuh: %d, want 409", s)
	}
	// Toko aktif terakhir tidak boleh dinonaktifkan.
	e.db.Model(&models.Store{}).Where("tenant_id = ? AND id <> ?", e.tenA.ID, e.storeA.ID).Update("active", false)
	if s, _ := e.do("PUT", "/api/stores/"+itoa(e.storeA.ID), tok, map[string]any{"name": "A", "active": false}); s != 409 {
		t.Fatalf("toko aktif terakhir: %d, want 409", s)
	}
	// Kasir tidak boleh mengelola toko.
	k := models.User{TenantID: e.tenA.ID, Username: "k", Name: "K", Role: models.RoleCashier, PasswordHash: "x", Active: true}
	e.db.Create(&k)
	kt := (&Auth{Secret: secret}).mustToken(t, &k, e.storeA.ID)
	if s, _ := e.do("GET", "/api/stores", kt, nil); s != 403 {
		t.Fatalf("kasir: %d, want 403", s)
	}
}

func itoa(n uint) string { return strconv.FormatUint(uint64(n), 10) }

func TestUsers_StoreIDsAndLimit(t *testing.T) {
	e := newTenantEnv(t)
	tok := e.tokenFor("usaha-a")
	s2 := models.Store{TenantID: e.tenA.ID, Name: "Cabang", Active: true}
	e.db.Create(&s2)
	// store_ids wajib, dan harus toko milik tenant.
	for name, ids := range map[string][]uint{"kosong": {}, "tenant lain": {e.storeB.ID}, "campur": {e.storeA.ID, e.storeB.ID}} {
		if s, _ := e.do("POST", "/api/users", tok, map[string]any{"username": "u" + name[:2], "name": "U", "role": "cashier", "password": "123456", "store_ids": ids}); s != 422 {
			t.Fatalf("%s: %d, want 422", name, s)
		}
	}
	s, b := e.do("POST", "/api/users", tok, map[string]any{"username": "dua", "name": "Dua", "role": "admin", "password": "rahasia123", "store_ids": []uint{e.storeA.ID, s2.ID, s2.ID}})
	var made struct {
		ID       string `json:"id"`
		StoreIDs []uint `json:"store_ids"`
	}
	_ = json.Unmarshal(b, &made)
	if s != 201 || len(made.StoreIDs) != 2 {
		t.Fatalf("buat admin: %d %s", s, b)
	}
	// Ubah akses: hanya cabang; tanpa store_ids = tidak berubah.
	if s, b := e.do("PUT", "/api/users/"+made.ID, tok, map[string]any{"username": "dua", "name": "Dua", "role": "admin", "store_ids": []uint{s2.ID}}); s != 200 {
		t.Fatalf("ubah akses: %d %s", s, b)
	}
	if s, _ := e.do("PUT", "/api/users/"+made.ID, tok, map[string]any{"username": "dua", "name": "Dua B", "role": "admin"}); s != 200 {
		t.Fatalf("ubah tanpa store_ids: %d", s)
	}
	_, b = e.do("GET", "/api/users", tok, nil)
	var list []struct {
		ID       string `json:"id"`
		Role     string `json:"role"`
		StoreIDs []uint `json:"store_ids"`
	}
	_ = json.Unmarshal(b, &list)
	for _, u := range list {
		if u.Role == "owner" && len(u.StoreIDs) != 0 {
			t.Fatalf("owner tidak punya baris akses: %s", b)
		}
		if u.ID == made.ID && !slices.Equal(u.StoreIDs, []uint{s2.ID}) {
			t.Fatalf("akses admin: %s", b)
		}
	}
	if s, _ := e.do("PUT", "/api/users/"+made.ID, tok, map[string]any{"username": "dua", "name": "Dua", "role": "admin", "store_ids": []uint{e.storeB.ID}}); s != 422 {
		t.Fatalf("akses toko tenant lain: %d, want 422", s)
	}
	// Batas pengguna.
	e.db.Model(&models.Tenant{}).Where("id = ?", e.tenA.ID).Update("max_users", 2) // owner + dua
	if s, _ := e.do("POST", "/api/users", tok, map[string]any{"username": "tiga", "name": "Tiga", "role": "cashier", "password": "123456", "store_ids": []uint{e.storeA.ID}}); s != 409 {
		t.Fatalf("lewat batas pengguna: %d, want 409", s)
	}
	// Nonaktifkan lalu aktifkan kembali saat penuh.
	e.do("PUT", "/api/users/"+made.ID, tok, map[string]any{"username": "dua", "name": "Dua", "role": "admin", "active": false})
	if s, _ := e.do("POST", "/api/users", tok, map[string]any{"username": "tiga", "name": "Tiga", "role": "cashier", "password": "123456", "store_ids": []uint{e.storeA.ID}}); s != 201 {
		t.Fatalf("buat setelah nonaktif: %d, want 201", s)
	}
	if s, _ := e.do("PUT", "/api/users/"+made.ID, tok, map[string]any{"username": "dua", "name": "Dua", "role": "admin", "active": true}); s != 409 {
		t.Fatalf("aktifkan saat penuh: %d, want 409", s)
	}
}

func (e *tenantEnv) platformToken() string {
	e.t.Helper()
	hash, _ := bcrypt.GenerateFromPassword([]byte("platform-rahasia"), bcrypt.MinCost)
	e.db.Create(&models.PlatformUser{Username: "root", Name: "Root", PasswordHash: string(hash), Active: true})
	s, b := e.do("POST", "/api/platform/auth/login", "", map[string]string{"username": "root", "password": "platform-rahasia"})
	var out struct{ Token string }
	_ = json.Unmarshal(b, &out)
	if s != 200 || out.Token == "" {
		e.t.Fatalf("login platform: %d %s", s, b)
	}
	return out.Token
}

func TestPlatform_AuthSeparation(t *testing.T) {
	e := newTenantEnv(t)
	pt := e.platformToken()
	tt := e.tokenFor("usaha-a")
	// Token tenant tidak berlaku di platform, dan sebaliknya.
	if s, _ := e.do("GET", "/api/platform/tenants", tt, nil); s != 401 {
		t.Fatalf("token tenant di platform: %d, want 401", s)
	}
	if s, _ := e.do("GET", "/api/platform/tenants", "", nil); s != 401 {
		t.Fatalf("tanpa token: %d, want 401", s)
	}
	if s, _ := e.do("GET", "/api/products", pt, nil); s != 401 {
		t.Fatalf("token platform di API tenant: %d, want 401", s)
	}
	if s, _ := e.do("GET", "/api/platform/tenants", pt, nil); s != 200 {
		t.Fatalf("daftar tenant: %d", s)
	}
	// Login gagal seragam dan dibatasi.
	for i := 0; i < 5; i++ {
		if s, _ := e.do("POST", "/api/platform/auth/login", "", map[string]string{"username": "root", "password": "salah"}); s != 401 {
			t.Fatalf("sandi salah: %d", s)
		}
	}
	if s, _ := e.do("POST", "/api/platform/auth/login", "", map[string]string{"username": "root", "password": "platform-rahasia"}); s != 429 {
		t.Fatalf("pembatas: %d, want 429", s)
	}
	// Pengelola dinonaktifkan: token lama ditolak.
	e.db.Model(&models.PlatformUser{}).Where("username = ?", "root").Update("active", false)
	if s, _ := e.do("GET", "/api/platform/tenants", pt, nil); s != 401 {
		t.Fatalf("pengelola nonaktif: %d, want 401", s)
	}
}

func TestPlatform_TenantLifecycle(t *testing.T) {
	e := newTenantEnv(t)
	pt := e.platformToken()
	body := map[string]any{"code": "Baru-Mart", "name": "Baru Mart", "business_type": "retail", "owner_username": "Bos", "owner_name": "Bos", "owner_password": "rahasia123"}
	s, b := e.do("POST", "/api/platform/tenants", pt, body)
	var made struct {
		ID         uint `json:"id"`
		Code       string
		MaxStores  int `json:"max_stores"`
		MaxUsers   int `json:"max_users"`
		StoreCount int `json:"store_count"`
		UserCount  int `json:"user_count"`
	}
	_ = json.Unmarshal(b, &made)
	if s != 201 || made.Code != "baru-mart" || made.MaxStores != 1 || made.MaxUsers != 5 || made.StoreCount != 1 || made.UserCount != 1 {
		t.Fatalf("buat tenant: %d %s", s, b)
	}
	if s, _ := e.do("POST", "/api/platform/tenants", pt, body); s != 409 {
		t.Fatalf("kode kembar: %d, want 409", s)
	}
	body["code"], body["business_type"] = "resto-1", "restaurant"
	if s, _ := e.do("POST", "/api/platform/tenants", pt, body); s != 422 {
		t.Fatalf("restaurant: %d, want 422", s)
	}
	// Owner baru bisa masuk dan modul preset aktif.
	if s, _ := e.login("baru-mart", "bos", "rahasia123"); s != 200 {
		t.Fatalf("login owner baru: %d", s)
	}
	ownTok := e.tokenForUser("baru-mart", "bos", "rahasia123")
	if s, _ := e.do("GET", "/api/reports/daily?from=2026-01-01&to=2026-01-02", ownTok, nil); s != 200 {
		t.Fatalf("laporan aktif dari preset: %d", s)
	}
	// Matikan modul: berlaku seketika (guard dibersihkan), data tetap. Kunci tak sah ditolak.
	path := "/api/platform/tenants/" + itoa(made.ID)
	if s, _ := e.do("PUT", path+"/features", pt, map[string]any{"features": []string{"pos.cashier"}}); s != 422 {
		t.Fatalf("fitur inti: %d, want 422", s)
	}
	if s, b := e.do("PUT", path+"/features", pt, map[string]any{"features": []string{"inventory.restock"}}); s != 200 {
		t.Fatalf("set fitur: %d %s", s, b)
	}
	if s, _ := e.do("GET", "/api/reports/daily?from=2026-01-01&to=2026-01-02", ownTok, nil); s != 403 {
		t.Fatalf("laporan setelah dimatikan: %d, want 403", s)
	}
	// Tangguhkan: semua permintaan tenant ditolak; aktifkan lagi memulihkan. Batas 0 tersimpan.
	upd := map[string]any{"name": "Baru Mart 2", "status": "suspended", "max_stores": 0, "max_users": 7}
	if s, b := e.do("PUT", path, pt, upd); s != 200 {
		t.Fatalf("tangguhkan: %d %s", s, b)
	}
	if s, _ := e.do("GET", "/api/products", ownTok, nil); s != 403 {
		t.Fatalf("tenant ditangguhkan: %d, want 403", s)
	}
	upd["status"] = "active"
	e.do("PUT", path, pt, upd)
	if s, _ := e.do("GET", "/api/products", ownTok, nil); s != 200 {
		t.Fatalf("setelah diaktifkan: %d, want 200", s)
	}
	_, b = e.do("GET", path, pt, nil)
	var d struct {
		MaxStores int            `json:"max_stores"`
		Name      string         `json:"name"`
		Stores    []models.Store `json:"stores"`
		Features  []string       `json:"features"`
	}
	_ = json.Unmarshal(b, &d)
	if d.MaxStores != 0 || d.Name != "Baru Mart 2" || len(d.Stores) != 1 || !slices.Equal(d.Features, []string{"inventory.restock"}) {
		t.Fatalf("detail: %s", b)
	}
	if s, _ := e.do("PUT", path, pt, map[string]any{"name": "x", "status": "mati"}); s != 422 {
		t.Fatalf("status tak sah: %d, want 422", s)
	}
	if s, _ := e.do("GET", "/api/platform/tenants/9999", pt, nil); s != 404 {
		t.Fatalf("tenant tak ada: %d, want 404", s)
	}
	if s, b := e.do("GET", "/api/platform/features", pt, nil); s != 200 || !bytes.Contains(b, []byte("reports.sales")) {
		t.Fatalf("katalog: %d %s", s, b)
	}
}

func (e *tenantEnv) tokenForUser(code, user, pass string) string {
	e.t.Helper()
	_, b := e.login(code, user, pass)
	var out struct{ Token string }
	_ = json.Unmarshal(b, &out)
	return out.Token
}

func TestLogin_RejectsOversizedFields(t *testing.T) {
	e := newTenantEnv(t)
	long := strings.Repeat("a", maxLoginField+1)
	if s, _ := e.login("usaha-a", long, "rahasia123"); s != 400 {
		t.Fatalf("username panjang harus 400, dapat %d", s)
	}
	if s, _ := e.login(long, "owner", "rahasia123"); s != 400 {
		t.Fatalf("kode usaha panjang harus 400, dapat %d", s)
	}
	if s, _ := e.login("usaha-a", strings.Repeat("a", maxLoginField), "rahasia123"); s != 401 {
		t.Fatalf("batas tepat harus tetap diproses (401), dapat %d", s)
	}
	if s, _ := e.login("usaha-a", "owner", "rahasia123"); s != 200 {
		t.Fatalf("login normal rusak: %d", s)
	}
}

// Rentetan login paralel dengan sandi salah tidak boleh menembus batas 5 tebakan per menit.
func TestLogin_ParallelGuessesCappedAtLimit(t *testing.T) {
	e := newTenantEnv(t)
	const n = 20
	codes := make(chan int, n)
	for i := 0; i < n; i++ {
		go func() {
			s, _ := e.login("usaha-a", "owner", "salah-salah")
			codes <- s
		}()
	}
	got401, got429 := 0, 0
	for i := 0; i < n; i++ {
		switch <-codes {
		case 401:
			got401++
		case 429:
			got429++
		}
	}
	if got401 != 5 || got429 != n-5 {
		t.Fatalf("harus tepat 5 tebakan diproses: 401=%d 429=%d", got401, got429)
	}
}
