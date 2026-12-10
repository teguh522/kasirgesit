package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
)

func i64(v int64) *int64   { return &v }
func str(v string) *string { return &v }

func okShift(cashier string) shiftInput {
	return shiftInput{ID: uuid.NewString(), CashierID: cashier, OpenedAt: "2026-12-10T08:00:00+07:00", OpeningCash: 200000}
}

func closeIt(s shiftInput) shiftInput {
	s.ClosedAt, s.ExpectedCash, s.CountedCash = str("2026-12-10T16:00:00+07:00"), i64(850000), i64(845000)
	s.Note = "Selisih receh"
	return s
}

func TestValidateShift(t *testing.T) {
	c := uuid.NewString()
	cases := []struct {
		name   string
		mutate func(*shiftInput)
		want   string // "" = valid
	}{
		{"terbuka valid", func(s *shiftInput) {}, ""},
		{"tertutup valid", func(s *shiftInput) { *s = closeIt(*s) }, ""},
		{"id salah", func(s *shiftInput) { s.ID = "x" }, "ID shift"},
		{"kasir salah", func(s *shiftInput) { s.CashierID = "x" }, "ID kasir"},
		{"waktu buka salah", func(s *shiftInput) { s.OpenedAt = "kemarin" }, "Waktu buka"},
		{"modal minus", func(s *shiftInput) { s.OpeningCash = -1 }, "Modal awal"},
		{"catatan terlalu panjang", func(s *shiftInput) { s.Note = strings.Repeat("a", 201) }, "Catatan"},
		{"penutupan tidak lengkap", func(s *shiftInput) { s.ClosedAt = str("2026-12-10T16:00:00+07:00") }, "tidak lengkap"},
		{"tutup sebelum buka", func(s *shiftInput) { *s = closeIt(*s); s.ClosedAt = str("2026-12-10T07:00:00+07:00") }, "lebih awal"},
		{"uang tutup minus", func(s *shiftInput) { *s = closeIt(*s); s.CountedCash = i64(-5) }, "penutupan"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := okShift(c)
			tc.mutate(&in)
			_, _, msg := validateShift(&in)
			if tc.want == "" && msg != "" || tc.want != "" && !strings.Contains(msg, tc.want) {
				t.Fatalf("pesan %q, want memuat %q", msg, tc.want)
			}
		})
	}
}

// ---- tes database ----

func (e *env) postShifts(token string, body any) (int, syncResp, string) {
	e.t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/sync/shifts", bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	middleware.Chain(http.HandlerFunc((&Sync{DB: e.db}).Shifts), middleware.Auth(secret),
		middleware.RequireRole(models.RoleAdmin, models.RoleCashier)).ServeHTTP(rec, req)
	var out syncResp
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out, rec.Body.String()
}

func shiftReq(s ...shiftInput) shiftsRequest { return shiftsRequest{DeviceID: "UABY", Shifts: s} }

func TestShift_OpenThenCloseThenResend(t *testing.T) {
	e := newEnv(t)
	tok := e.token(e.cashier, models.RoleCashier, 1)
	open := okShift(e.cashier)

	_, out, body := e.postShifts(tok, shiftReq(open))
	want(t, out.Results[0], statusCreated)
	_, out, _ = e.postShifts(tok, shiftReq(open))
	want(t, out.Results[0], statusDuplicate)

	closed := closeIt(open)
	_, out, _ = e.postShifts(tok, shiftReq(closed))
	want(t, out.Results[0], statusUpdated)
	_, out, _ = e.postShifts(tok, shiftReq(closed))
	want(t, out.Results[0], statusDuplicate)

	// Shift tertutup tidak bisa diubah lagi.
	again := closed
	again.CountedCash = i64(1)
	_, out, _ = e.postShifts(tok, shiftReq(again))
	want(t, out.Results[0], statusDuplicate)

	var got models.Shift
	if err := e.db.First(&got, "id = ?", open.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.ClosedAt == nil || *got.CountedCash != 845000 || *got.ExpectedCash != 850000 || got.Note != "Selisih receh" || got.OpeningCash != 200000 || got.DeviceID != "UABY" {
		t.Fatalf("shift tersimpan salah: %+v (%s)", got, body)
	}
	if e.count(&models.Shift{}) != 1 {
		t.Fatal("harus tetap satu baris")
	}
}

func TestShift_CreatedAlreadyClosed(t *testing.T) {
	e := newEnv(t)
	_, out, _ := e.postShifts(e.token(e.cashier, models.RoleCashier, 1), shiftReq(closeIt(okShift(e.cashier))))
	want(t, out.Results[0], statusCreated)
}

func TestShift_RejectsUnknownCashierAndOtherStoreID(t *testing.T) {
	e := newEnv(t)
	_, out, _ := e.postShifts(e.token(e.cashier, models.RoleCashier, 1), shiftReq(okShift(uuid.NewString())))
	want(t, out.Results[0], statusRejected)

	// ID yang sudah dimiliki toko 2 tidak boleh bocor sebagai "duplicate".
	other := uuid.NewString()
	e.db.Create(&models.User{ID: other, TenantID: 2, Username: "z", Name: "Z", Role: models.RoleCashier, PasswordHash: "x", Active: true})
	e.db.Create(&models.UserStore{UserID: other, StoreID: 2})
	s2 := okShift(other)
	_, out, _ = e.postShifts(e.token(other, models.RoleCashier, 2), shiftReq(s2))
	want(t, out.Results[0], statusCreated)
	s1 := okShift(e.cashier)
	s1.ID = s2.ID
	_, out, _ = e.postShifts(e.token(e.cashier, models.RoleCashier, 1), shiftReq(s1))
	want(t, out.Results[0], statusRejected)
	_, out, _ = e.postShifts(e.token(e.cashier, models.RoleCashier, 1), shiftReq(closeIt(s1)))
	want(t, out.Results[0], statusRejected)
	var sh models.Shift
	e.db.First(&sh, "id = ?", s2.ID)
	if sh.ClosedAt != nil || sh.StoreID != 2 {
		t.Fatal("shift toko lain tidak boleh berubah")
	}
}

func TestShift_RequestLevelErrors(t *testing.T) {
	e := newEnv(t)
	tok := e.token(e.cashier, models.RoleCashier, 1)
	if code, _, _ := e.postShifts(tok, shiftsRequest{DeviceID: "", Shifts: []shiftInput{okShift(e.cashier)}}); code != 400 {
		t.Fatalf("device kosong: %d", code)
	}
	if code, _, _ := e.postShifts(tok, shiftReq()); code != 400 {
		t.Fatalf("kosong: %d", code)
	}
	if code, _, _ := e.postShifts(tok, shiftsRequest{DeviceID: "UABY", Shifts: make([]shiftInput, maxShiftsPerRequest+1)}); code != 400 {
		t.Fatalf("terlalu banyak: %d", code)
	}
}

func TestSale_WithShiftRules(t *testing.T) {
	e := newEnv(t)
	tok := e.token(e.cashier, models.RoleCashier, 1)

	// Shift belum dikirim -> ditolak, tidak ada perubahan.
	sh := okShift(e.cashier)
	s := e.sale("UABY-20261210-0001", e.cashier)
	s.ShiftID = &sh.ID
	_, out, _ := e.post(tok, e.req(s))
	want(t, out.Results[0], statusRejected)
	if !strings.Contains(out.Results[0].Error, "Shift") || e.count(&models.Sale{}) != 0 || e.stock(e.p1) != 10 {
		t.Fatalf("harus ditolak tanpa efek: %q", out.Results[0].Error)
	}

	// Setelah shift dikirim -> diterima dan shift_id tersimpan.
	e.postShifts(tok, shiftReq(sh))
	_, out, _ = e.post(tok, e.req(s))
	want(t, out.Results[0], statusCreated)
	var got models.Sale
	e.db.First(&got, "id = ?", s.ID)
	if got.ShiftID == nil || *got.ShiftID != sh.ID {
		t.Fatalf("shift_id = %v", got.ShiftID)
	}

	// Shift milik toko lain tidak dikenali.
	other := uuid.NewString()
	e.db.Create(&models.User{ID: other, TenantID: 2, Username: "z", Name: "Z", Role: models.RoleCashier, PasswordHash: "x", Active: true})
	e.db.Create(&models.UserStore{UserID: other, StoreID: 2})
	sh2 := okShift(other)
	e.postShifts(e.token(other, models.RoleCashier, 2), shiftReq(sh2))
	s2 := e.sale("UABY-20261210-0002", e.cashier)
	s2.ShiftID = &sh2.ID
	_, out, _ = e.post(tok, e.req(s2))
	want(t, out.Results[0], statusRejected)

	// Tanpa shift (transaksi lama) tetap diterima.
	s3 := e.sale("UABY-20261210-0003", e.cashier)
	_, out, _ = e.post(tok, e.req(s3))
	want(t, out.Results[0], statusCreated)
}
