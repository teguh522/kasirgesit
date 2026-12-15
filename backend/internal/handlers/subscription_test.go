package handlers

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"kasirgesit/internal/models"
)

func day(offset int) string {
	return time.Now().In(time.FixedZone("WIB", 7*3600)).AddDate(0, 0, offset).Format("2006-01-02")
}

func (e *tenantEnv) putTenant(tok string, id uint, body map[string]any) (int, []byte) {
	base := map[string]any{"name": "Usaha", "status": "active", "max_stores": 3, "max_users": 10}
	for k, v := range body {
		base[k] = v
	}
	return e.do("PUT", fmt.Sprintf("/api/platform/tenants/%d", id), tok, base)
}

func setSub(e *tenantEnv, id uint, plan, start, end string) {
	e.db.Model(&models.Tenant{}).Where("id = ?", id).Updates(map[string]any{"plan": plan, "subscription_start": start, "subscription_end": end})
}

func TestSubscription_PlatformUpdateAndValidation(t *testing.T) {
	e := newTenantEnv(t)
	pt := e.platformToken()
	bad := []map[string]any{
		{"plan": "weekly", "subscription_start": day(0), "subscription_end": day(7)},
		{"plan": "", "subscription_start": day(0), "subscription_end": day(7)},
		{"plan": "monthly", "subscription_start": day(0)},
		{"plan": "monthly", "subscription_start": "31/12/2026", "subscription_end": "2027-01-30"},
		{"plan": "monthly", "subscription_start": day(5), "subscription_end": day(1)},
	}
	for i, b := range bad {
		if c, body := e.putTenant(pt, e.tenA.ID, b); c != 422 {
			t.Fatalf("kasus %d: %d %s, want 422", i, c, body)
		}
	}
	c, body := e.putTenant(pt, e.tenA.ID, map[string]any{"plan": "monthly", "subscription_start": day(-25), "subscription_end": day(5)})
	if c != 200 {
		t.Fatalf("simpan: %d %s", c, body)
	}
	var d struct {
		Plan  string `json:"plan"`
		State string `json:"subscription_state"`
		Days  *int   `json:"days_left"`
	}
	_ = json.Unmarshal(body, &d)
	if d.Plan != "monthly" || d.State != "expiring" || d.Days == nil || *d.Days != 5 {
		t.Fatalf("detail: %+v", d)
	}
	// Tanpa field langganan: tidak diubah.
	if c, _ := e.putTenant(pt, e.tenA.ID, map[string]any{"name": "Baru"}); c != 200 {
		t.Fatal(c)
	}
	var tn models.Tenant
	e.db.First(&tn, e.tenA.ID)
	if tn.Plan != "monthly" || tn.SubscriptionEnd != day(5) {
		t.Fatalf("langganan berubah tanpa diminta: %+v", tn)
	}
	// Daftar memuat status; tenant lain tanpa batas.
	_, lb := e.do("GET", "/api/platform/tenants", pt, nil)
	var rows []struct {
		ID    uint   `json:"id"`
		State string `json:"subscription_state"`
	}
	_ = json.Unmarshal(lb, &rows)
	got := map[uint]string{}
	for _, r := range rows {
		got[r.ID] = r.State
	}
	if got[e.tenA.ID] != "expiring" || got[e.tenB.ID] != "none" {
		t.Fatalf("daftar: %v", got)
	}
	// Kosongkan: tanpa batas.
	if c, b := e.putTenant(pt, e.tenA.ID, map[string]any{"plan": "", "subscription_start": "", "subscription_end": ""}); c != 200 {
		t.Fatalf("kosongkan: %d %s", c, b)
	}
	e.db.First(&tn, e.tenA.ID)
	if tn.Plan != "" || tn.SubscriptionEnd != "" {
		t.Fatalf("tidak dikosongkan: %+v", tn)
	}
	// Tercatat di log usaha.
	var n int64
	e.db.Model(&models.ActivityLog{}).Where("tenant_id = ? AND action = ?", e.tenA.ID, "subscription.update").Count(&n)
	if n != 2 {
		t.Fatalf("log subscription.update = %d, want 2", n)
	}
}

func TestSubscription_Enforcement(t *testing.T) {
	e := newTenantEnv(t)
	tokA, tokB := e.tokenFor("usaha-a"), e.tokenFor("usaha-b")

	// Banner: sesi memuat langganan.
	setSub(e, e.tenA.ID, "yearly", day(-360), day(5))
	c, b := e.login("usaha-a", "owner", "rahasia123")
	var sess struct {
		Subscription struct{ Plan, Start, End string } `json:"subscription"`
	}
	_ = json.Unmarshal(b, &sess)
	if c != 200 || sess.Subscription.Plan != "yearly" || sess.Subscription.End != day(5) {
		t.Fatalf("sesi: %d %s", c, b)
	}
	if c, _ := e.do("GET", "/api/me", tokA, nil); c != 200 {
		t.Fatalf("H-5 harus lolos: %d", c)
	}

	// Masa tenggang (3 hari lewat): masih bisa dipakai.
	setSub(e, e.tenA.ID, "monthly", day(-33), day(-3))
	if c, _ := e.do("GET", "/api/me", tokA, nil); c != 200 {
		t.Fatalf("grace harus lolos: %d", c)
	}
	if c, _ := e.login("usaha-a", "owner", "rahasia123"); c != 200 {
		t.Fatalf("login grace: %d", c)
	}

	// Lewat masa tenggang: diblokir di guard dan login.
	setSub(e, e.tenA.ID, "monthly", day(-34), day(-4))
	c, b = e.do("GET", "/api/me", tokA, nil)
	if c != 403 || !strings.Contains(string(b), "Masa langganan usaha Anda sudah habis") {
		t.Fatalf("guard expired: %d %s", c, b)
	}
	if c, b := e.login("usaha-a", "owner", "rahasia123"); c != 403 || !strings.Contains(string(b), "langganan") {
		t.Fatalf("login expired: %d %s", c, b)
	}
	if c, _ := e.do("POST", "/api/auth/switch-store", tokA, map[string]any{"store_id": e.storeA.ID}); c != 403 {
		t.Fatalf("switch-store expired: %d", c)
	}
	// Usaha lain tidak terpengaruh.
	if c, _ := e.do("GET", "/api/me", tokB, nil); c != 200 {
		t.Fatalf("tenant lain: %d", c)
	}
	// Diperpanjang: langsung pulih.
	setSub(e, e.tenA.ID, "monthly", day(0), day(30))
	if c, _ := e.do("GET", "/api/me", tokA, nil); c != 200 {
		t.Fatalf("setelah perpanjang: %d", c)
	}
}
