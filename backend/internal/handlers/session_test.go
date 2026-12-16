package handlers

import (
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"kasirgesit/internal/audit"
	"kasirgesit/internal/models"
)

func (e *tenantEnv) status(tok string) int {
	s, _ := e.do("GET", "/api/me", tok, nil)
	return s
}

func TestSession_ChangePasswordIssuesFreshTokenAndRevokesOthers(t *testing.T) {
	e := newTenantEnv(t)
	other, mine := e.tokenFor("usaha-a"), e.tokenFor("usaha-a") // dua perangkat
	s, b := e.changePw(mine, "rahasia123", "sandi-baru-123")
	if s != 200 || tokenIn(b) == "" {
		t.Fatalf("ganti sandi: %d %s", s, b)
	}
	if e.status(other) != 401 || e.status(mine) != 401 {
		t.Fatal("kedua token lama harus ditolak")
	}
	if e.status(tokenIn(b)) != 200 {
		t.Fatal("token baru harus berlaku")
	}
	// token baru bisa dipakai lagi (versi tersimpan benar)
	if s, _ := e.changePw(tokenIn(b), "sandi-baru-123", "sandi-baru-456"); s != 200 {
		t.Fatalf("ganti sandi kedua: %d", s)
	}
}

func TestSession_LogoutAllKeepsCallerAndIsLogged(t *testing.T) {
	e := newTenantEnv(t)
	other, mine := e.tokenFor("usaha-a"), e.tokenFor("usaha-a")
	s, b := e.do("POST", "/api/auth/logout-all", mine, nil)
	if s != 200 {
		t.Fatalf("logout-all: %d %s", s, b)
	}
	fresh := tokenIn(string(b))
	if e.status(other) != 401 || e.status(mine) != 401 || e.status(fresh) != 200 {
		t.Fatalf("other=%d mine=%d fresh=%d", e.status(other), e.status(mine), e.status(fresh))
	}
	if r := auditRows(e.db, audit.LogoutAll); len(r) != 1 {
		t.Fatalf("log: %v", r)
	}
	if s, _ := e.do("POST", "/api/auth/logout-all", "", nil); s != 401 {
		t.Fatalf("tanpa token: %d", s)
	}
	// login ulang sesudahnya bekerja
	if e.status(e.tokenFor("usaha-a")) != 200 {
		t.Fatal("login baru harus berlaku")
	}
}

func TestSession_OwnerChangesRevokeThatUser(t *testing.T) {
	e := newTenantEnv(t)
	owner := e.tokenFor("usaha-a")
	mk := func(name string) string {
		if s, b := e.do("POST", "/api/users", owner, map[string]any{"username": name, "name": name, "role": "cashier", "password": "123456", "store_ids": []uint{e.storeA.ID}}); s != 201 {
			t.Fatalf("buat %s: %d %s", name, s, b)
		}
		return e.tokenForUser("usaha-a", name, "123456")
	}
	id := func(name string) string {
		var u models.User
		e.db.First(&u, "username = ? AND tenant_id = ?", name, e.tenA.ID)
		return u.ID
	}
	put := func(name string, body map[string]any) {
		body["username"], body["name"] = name, name
		if s, b := e.do("PUT", "/api/users/"+id(name), owner, body); s != 200 {
			t.Fatalf("ubah %s: %d %s", name, s, b)
		}
	}
	tokens := map[string]string{"reset": mk("reset"), "nonaktif": mk("nonaktif"), "peran": mk("peran"), "toko": mk("toko"), "sama": mk("sama")}

	put("reset", map[string]any{"role": "cashier", "password": "999999"})
	put("nonaktif", map[string]any{"role": "cashier", "active": false})
	put("peran", map[string]any{"role": "admin"})
	put("toko", map[string]any{"role": "cashier", "store_ids": []uint{e.storeA.ID}})
	put("sama", map[string]any{"role": "cashier"}) // tanpa perubahan berarti

	for _, n := range []string{"reset", "nonaktif", "peran", "toko"} {
		if e.status(tokens[n]) != 401 {
			t.Errorf("%s: token harus dicabut", n)
		}
	}
	if e.status(tokens["sama"]) != 200 {
		t.Error("sama: tanpa perubahan sandi/peran/status/toko, token harus tetap berlaku")
	}
	if e.status(owner) != 200 {
		t.Error("owner tidak terpengaruh")
	}
	// pengguna dinonaktifkan tidak bisa masuk lagi dan reset memakai sandi baru
	if s, _ := e.login("usaha-a", "reset", "123456"); s != 401 {
		t.Errorf("sandi lama: %d", s)
	}
	if s, _ := e.login("usaha-a", "reset", "999999"); s != 200 {
		t.Errorf("sandi baru: %d", s)
	}
}

func TestSession_DeactivatedTokenAndSwitchStoreRejected(t *testing.T) {
	e := newTenantEnv(t)
	hash, _ := bcrypt.GenerateFromPassword([]byte("1234"), bcrypt.MinCost)
	u := models.User{TenantID: e.tenA.ID, Username: "kasir", Name: "K", Role: models.RoleCashier, PasswordHash: string(hash), Active: true}
	e.db.Create(&u)
	e.db.Create(&models.UserStore{UserID: u.ID, StoreID: e.storeA.ID})
	tok := e.tokenForUser("usaha-a", "kasir", "1234")
	if e.status(tok) != 200 {
		t.Fatal("awal")
	}
	// dinonaktifkan langsung di database (tanpa naik versi): tetap ditolak karena active=false
	e.db.Model(&u).Update("active", false)
	if e.status(tok) != 401 {
		t.Fatal("pengguna nonaktif harus ditolak")
	}
	// switch-store dengan token yang dicabut ditolak (rute tanpa TenantGuard)
	e.db.Model(&u).Updates(map[string]any{"active": true, "token_version": 5})
	if s, _ := e.do("POST", "/api/auth/switch-store", tok, map[string]any{"store_id": e.storeA.ID}); s != 401 {
		t.Fatalf("switch-store dengan token lama: %d", s)
	}
}

func TestSession_RevocationBeatsGuardCache(t *testing.T) {
	e := newTenantEnv(t)
	e.guard.TTL = time.Minute // cache aktif
	a, b := e.tokenFor("usaha-a"), e.tokenFor("usaha-a")
	if e.status(a) != 200 || e.status(b) != 200 { // mengisi cache
		t.Fatal("awal")
	}
	e.do("POST", "/api/auth/logout-all", b, nil)
	if e.status(a) != 401 {
		t.Fatal("cache harus dikosongkan saat sesi dicabut")
	}
}
