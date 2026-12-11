package handlers

import (
	"encoding/csv"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"kasirgesit/internal/audit"
	"kasirgesit/internal/models"
)

func TestPrune_DeletesOnlyOldRowsInBatches(t *testing.T) {
	e := newTenantEnv(t)
	now := time.Now()
	ins := func(n int, age time.Duration, tag string) {
		err := e.db.Exec(`INSERT INTO activity_logs (tenant_id, store_id, user_id, role, action, entity_type, entity_id, summary, created_at)
			SELECT ?, 0, ?, 'owner', 'user.update', '', '', ?, ? FROM generate_series(1, ?)`,
			e.tenA.ID, e.ownerA.ID, tag, now.Add(-age), n).Error
		if err != nil {
			t.Fatal(err)
		}
	}
	ins(5001, 200*24*time.Hour, "lama") // lebih dari satu batch
	ins(3, 100*24*time.Hour, "baru")
	ins(2, 182*24*time.Hour, "hampir")

	if n, _ := audit.Prune(e.db, 0, now); n != 0 {
		t.Fatalf("0 hari = nonaktif, dihapus %d", n)
	}
	n, err := audit.Prune(e.db, 183, now)
	if err != nil || n != 5001 {
		t.Fatalf("dihapus %d err %v, want 5001", n, err)
	}
	var left int64
	e.db.Model(&models.ActivityLog{}).Count(&left)
	if left != 5 {
		t.Fatalf("sisa %d, want 5 (baru dan hampir kedaluwarsa tetap)", left)
	}
	if n, _ := audit.Prune(e.db, 183, now); n != 0 {
		t.Fatalf("putaran kedua harus 0, dapat %d", n)
	}
}

func (e *tenantEnv) export(tok, query string) (int, string, map[string]string) {
	e.t.Helper()
	req := httptest.NewRequest("GET", "/api/activity-logs/export"+query, nil)
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	req.RemoteAddr = "10.0.0.1:1234"
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, req)
	hdr := map[string]string{}
	for k := range rec.Header() {
		hdr[k] = rec.Header().Get(k)
	}
	return rec.Code, rec.Body.String(), hdr
}

func TestActivityExport_CSV(t *testing.T) {
	e := newTenantEnv(t)
	tok := e.tokenFor("usaha-a")
	// satu catatan dengan awalan rumus dan koma/kutip di keterangan
	e.db.Create(&models.ActivityLog{TenantID: e.tenA.ID, StoreID: e.storeA.ID, UserID: e.ownerA.ID, Role: "owner",
		Action: audit.ProductUpdate, Summary: `=HYPERLINK("x"), "ganda"`})
	code, body, hdr := e.export(tok, "")
	if code != 200 || !strings.HasPrefix(body, "\uFEFF") || !strings.HasPrefix(hdr["Content-Type"], "text/csv") ||
		!strings.Contains(hdr["Content-Disposition"], `filename="log-aktivitas.csv"`) {
		t.Fatalf("respons: %d %v", code, hdr)
	}
	recs, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(body, "\uFEFF"))).ReadAll()
	if err != nil {
		t.Fatalf("csv tidak sah: %v\n%s", err, body)
	}
	if strings.Join(recs[0], "|") != "Waktu|Pengguna|Peran|Toko|Tindakan|Keterangan" {
		t.Fatalf("header: %v", recs[0])
	}
	var found []string
	for _, r := range recs[1:] {
		if r[4] == audit.ProductUpdate {
			found = r
		}
	}
	if found == nil || found[1] != "Owner usaha-a" || found[3] != e.storeA.Name || found[5] != `'=HYPERLINK("x"), "ganda"` {
		t.Fatalf("baris produk: %v", found)
	}
	// ekspor dicatat; filter tindakan; nama berkas memuat rentang tanggal
	if r := auditRows(e.db, audit.ActivityExport); len(r) != 1 || !strings.Contains(r[0], "baris") {
		t.Fatalf("log ekspor: %v", r)
	}
	_, body, hdr = e.export(tok, "?action=product.update&from=2026-01-01&to=2026-12-31")
	recs, _ = csv.NewReader(strings.NewReader(strings.TrimPrefix(body, "\uFEFF"))).ReadAll()
	if len(recs) != 2 || !strings.Contains(hdr["Content-Disposition"], "log-aktivitas-2026-01-01-sd-2026-12-31.csv") {
		t.Fatalf("filter: %v %v", recs, hdr)
	}
	if s, _, _ := e.export(tok, "?action=ngawur"); s != 422 {
		t.Fatalf("filter tidak sah: %d", s)
	}
}

func TestActivityExport_AccessAndLimit(t *testing.T) {
	e := newTenantEnv(t)
	tokA := e.tokenFor("usaha-a")
	if s, _, _ := e.export("", ""); s != 401 {
		t.Fatalf("tanpa token: %d", s)
	}
	e.do("POST", "/api/users", tokA, map[string]any{"username": "sari", "name": "Sari", "role": "admin", "password": "rahasia-sari-1", "store_ids": []uint{e.storeA.ID}})
	if s, _, _ := e.export(e.tokenForUser("usaha-a", "sari", "rahasia-sari-1"), ""); s != 403 {
		t.Fatalf("admin: %d", s)
	}
	// tenant lain tidak mendapat baris tenant A
	_, body, _ := e.export(e.tokenFor("usaha-b"), "")
	if strings.Contains(body, "user.create") {
		t.Fatalf("bocor lintas tenant:\n%s", body)
	}
	// melebihi batas: 422 tanpa CSV
	e.db.Exec(`INSERT INTO activity_logs (tenant_id, store_id, user_id, role, action, entity_type, entity_id, summary, created_at)
		SELECT ?, 0, ?, 'owner', 'user.update', '', '', 'x', now() FROM generate_series(1, ?)`, e.tenA.ID, e.ownerA.ID, activityExportMax+1)
	s, msg, _ := e.export(tokA, "")
	if s != 422 || !strings.Contains(msg, "Persempit rentang tanggal") || strings.HasPrefix(msg, "\uFEFF") {
		t.Fatalf("batas: %d %s", s, msg)
	}
	var n int64
	e.db.Model(&models.ActivityLog{}).Where("action = ? AND tenant_id = ?", audit.ActivityExport, e.tenA.ID).Count(&n)
	if n != 0 {
		t.Fatalf("ekspor gagal tidak boleh dicatat, tercatat %d", n)
	}
}

func TestActivityList_ReportsRetention(t *testing.T) {
	e := newTenantEnv(t)
	_, b := e.do("GET", "/api/activity-logs", e.tokenFor("usaha-a"), nil)
	if !strings.Contains(string(b), fmt.Sprintf(`"retention_days":%d`, 183)) {
		t.Fatalf("retention_days: %s", b)
	}
}
