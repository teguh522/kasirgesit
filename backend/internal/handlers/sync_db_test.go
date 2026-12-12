package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"kasirgesit/internal/database"
	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
)

// Tes ini butuh Postgres. Jalankan dengan TEST_DB_DSN (lihat backend/doc/dev-workflow.md).
// Tabel DIHAPUS dan dibuat ulang, jadi nama database wajib memuat "test".

var secret = []byte("0123456789abcdef0123456789abcdef0123")

type env struct {
	t        *testing.T
	db       *gorm.DB
	handler  http.Handler
	admin    string
	cashier  string
	cashier2 string
	inactive string
	p1, p2   string // toko 1
	deleted  string // toko 1, soft delete
	other    string // toko 2
}

func newEnv(t *testing.T) *env {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Skip("TEST_DB_DSN tidak diisi: tes database dilewati")
	}
	if !strings.Contains(strings.ToLower(dsn), "test") {
		t.Fatal("TEST_DB_DSN harus mengarah ke database yang namanya memuat 'test' (tes menghapus tabel)")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	ms := database.Models()
	for i := len(ms) - 1; i >= 0; i-- {
		if err := db.Migrator().DropTable(ms[i]); err != nil {
			t.Fatal(err)
		}
	}
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}

	e := &env{t: t, db: db,
		admin: uuid.NewString(), cashier: uuid.NewString(), cashier2: uuid.NewString(), inactive: uuid.NewString(),
		p1: uuid.NewString(), p2: uuid.NewString(), deleted: uuid.NewString(), other: uuid.NewString(),
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	// Tenant i memiliki toko i, supaya store_id di token sekaligus menentukan tenant (lihat token()).
	must(db.Create(&models.Tenant{ID: 1, Code: "usaha-a", Name: "Usaha A", BusinessType: "retail", Status: models.TenantActive}).Error)
	must(db.Create(&models.Tenant{ID: 2, Code: "usaha-b", Name: "Usaha B", BusinessType: "retail", Status: models.TenantActive}).Error)
	must(db.Create(&models.Store{ID: 1, TenantID: 1, Active: true, Name: "Toko A"}).Error)
	must(db.Create(&models.Store{ID: 2, TenantID: 2, Active: true, Name: "Toko B"}).Error)
	for _, u := range []models.User{
		{ID: e.admin, TenantID: 1, Username: "admin", Name: "Admin", Role: models.RoleAdmin, PasswordHash: "x", Active: true},
		{ID: e.cashier, TenantID: 1, Username: "sari", Name: "Sari", Role: models.RoleCashier, PasswordHash: "x", Active: true},
		{ID: e.cashier2, TenantID: 1, Username: "budi", Name: "Budi", Role: models.RoleCashier, PasswordHash: "x", Active: true},
		{ID: e.inactive, TenantID: 1, Username: "lama", Name: "Lama", Role: models.RoleCashier, PasswordHash: "x", Active: true},
	} {
		must(db.Create(&u).Error)
		must(db.Create(&models.UserStore{UserID: u.ID, StoreID: 1}).Error)
	}
	must(db.Model(&models.User{}).Where("id = ?", e.inactive).Update("active", false).Error)
	for _, p := range []models.Product{
		{ID: e.p1, StoreID: 1, Barcode: "111", Name: "Kopi", CostPrice: 12000, SellPrice: 18000, Stock: 10, Active: true},
		{ID: e.p2, StoreID: 1, Barcode: "222", Name: "Roti", CostPrice: 9000, SellPrice: 16000, Stock: 5, Active: true},
		{ID: e.deleted, StoreID: 1, Barcode: "333", Name: "Lama", SellPrice: 1000, Stock: 3, Active: true},
		{ID: e.other, StoreID: 2, Barcode: "111", Name: "Milik toko lain", SellPrice: 1000, Stock: 9, Active: true},
	} {
		must(db.Create(&p).Error)
	}
	must(db.Delete(&models.Product{}, "id = ?", e.deleted).Error)

	e.handler = middleware.Chain(http.HandlerFunc((&Sync{DB: db}).Transactions),
		middleware.Auth(secret), middleware.RequireRole(models.RoleOwner, models.RoleAdmin, models.RoleCashier))
	return e
}

func (e *env) token(userID, role string, store uint) string {
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, middleware.Claims{
		TenantID: store, StoreID: store, Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: userID, Audience: jwt.ClaimStrings{middleware.AudTenant},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}).SignedString(secret)
	if err != nil {
		e.t.Fatal(err)
	}
	return tok
}

type syncResp struct {
	Results []saleResult `json:"results"`
}

func (e *env) post(token string, body any) (int, syncResp, string) {
	e.t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/sync/transactions", bytes.NewReader(b))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	var out syncResp
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out, rec.Body.String()
}

// sale membuat transaksi valid: 2x Kopi (18.000) + 1x Roti (16.000) = 52.000, diskon 2.000, tunai 100.000.
func (e *env) sale(receipt, cashier string) saleInput {
	return saleInput{
		ID: uuid.NewString(), ReceiptNo: receipt, CashierID: cashier, SoldAt: "2026-12-10T09:30:00+07:00",
		Subtotal: 52000, Discount: 2000, Total: 50000, Paid: 100000, Change: 50000,
		Items: []itemInput{
			{ProductID: e.p1, Barcode: "111", Name: "Kopi", Qty: 2, UnitPrice: 18000, CostPrice: 12000, LineTotal: 36000},
			{ProductID: e.p2, Barcode: "222", Name: "Roti", Qty: 1, UnitPrice: 16000, CostPrice: 9000, LineTotal: 16000},
		},
		Payments: []paymentInput{{Method: "cash", Amount: 50000}},
	}
}

func (e *env) req(sales ...saleInput) syncRequest { return syncRequest{DeviceID: "UABY", Sales: sales} }

func (e *env) stock(id string) int {
	e.t.Helper()
	var p models.Product
	if err := e.db.Unscoped().First(&p, "id = ?", id).Error; err != nil {
		e.t.Fatal(err)
	}
	return p.Stock
}

func (e *env) count(model any) int64 {
	e.t.Helper()
	var n int64
	if err := e.db.Unscoped().Model(model).Count(&n).Error; err != nil {
		e.t.Fatal(err)
	}
	return n
}

func want(t *testing.T, r saleResult, status string) {
	t.Helper()
	if r.Status != status {
		t.Fatalf("status = %q (%s), want %q", r.Status, r.Error, status)
	}
}

func TestSync_CreatedWritesEverythingAndReducesStock(t *testing.T) {
	e := newEnv(t)
	var before models.Product
	e.db.First(&before, "id = ?", e.p1)

	s := e.sale("UABY-20261210-0001", e.cashier)
	code, out, body := e.post(e.token(e.cashier, models.RoleCashier, 1), e.req(s))
	if code != 200 {
		t.Fatalf("code %d: %s", code, body)
	}
	want(t, out.Results[0], statusCreated)

	var got models.Sale
	if err := e.db.Preload("Items").Preload("Payments").First(&got, "id = ?", s.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.Total != 50000 || got.Change != 50000 || got.StoreID != 1 || got.DeviceID != "UABY" || got.Status != "completed" {
		t.Fatalf("sale tersimpan salah: %+v", got)
	}
	if got.CashierID != e.cashier || got.SyncedBy != e.cashier {
		t.Fatalf("cashier/synced_by salah: %s / %s", got.CashierID, got.SyncedBy)
	}
	if len(got.Items) != 2 || len(got.Payments) != 1 || got.Payments[0].Amount != 50000 {
		t.Fatalf("anak tidak lengkap: %d item, %d bayar", len(got.Items), len(got.Payments))
	}
	if got.Items[0].Name == "" || got.Items[0].CostPrice == 0 && got.Items[1].CostPrice == 0 {
		t.Fatalf("salinan nama/HPP tidak tersimpan: %+v", got.Items)
	}
	if e.stock(e.p1) != 8 || e.stock(e.p2) != 4 {
		t.Fatalf("stok = %d/%d, want 8/4", e.stock(e.p1), e.stock(e.p2))
	}
	var mv []models.StockMovement
	e.db.Order("qty_change").Find(&mv, "reason = ?", "sale")
	if len(mv) != 2 || mv[0].QtyChange != -2 || mv[1].QtyChange != -1 || *mv[0].RefID != s.ID {
		t.Fatalf("kartu stok salah: %+v", mv)
	}
	var after models.Product
	e.db.First(&after, "id = ?", e.p1)
	if !after.UpdatedAt.After(before.UpdatedAt) {
		t.Fatal("updated_at produk harus naik agar pull sinkron membawa stok baru")
	}
}

func TestSync_IdempotentResendDoesNotDoubleCount(t *testing.T) {
	e := newEnv(t)
	tok := e.token(e.cashier, models.RoleCashier, 1)
	s := e.sale("UABY-20261210-0001", e.cashier)

	_, out, _ := e.post(tok, e.req(s))
	want(t, out.Results[0], statusCreated)
	_, out, _ = e.post(tok, e.req(s))
	want(t, out.Results[0], statusDuplicate)

	if e.count(&models.Sale{}) != 1 || e.count(&models.SaleItem{}) != 2 || e.count(&models.StockMovement{}) != 2 {
		t.Fatal("kirim ulang tidak boleh menambah baris")
	}
	if e.stock(e.p1) != 8 {
		t.Fatalf("stok berkurang dua kali: %d", e.stock(e.p1))
	}
}

func TestSync_SameSaleTwiceInOneRequest(t *testing.T) {
	e := newEnv(t)
	s := e.sale("UABY-20261210-0001", e.cashier)
	_, out, _ := e.post(e.token(e.cashier, models.RoleCashier, 1), e.req(s, s))
	want(t, out.Results[0], statusCreated)
	want(t, out.Results[1], statusDuplicate)
	if e.stock(e.p1) != 8 {
		t.Fatalf("stok = %d, want 8", e.stock(e.p1))
	}
}

func TestSync_RejectedChangesNothing(t *testing.T) {
	e := newEnv(t)
	s := e.sale("UABY-20261210-0001", e.cashier)
	s.Total = 99999 // tidak cocok
	_, out, _ := e.post(e.token(e.cashier, models.RoleCashier, 1), e.req(s))
	want(t, out.Results[0], statusRejected)
	if !strings.Contains(out.Results[0].Error, "Total") {
		t.Fatalf("pesan: %q", out.Results[0].Error)
	}
	if e.count(&models.Sale{}) != 0 || e.stock(e.p1) != 10 {
		t.Fatal("transaksi ditolak tidak boleh mengubah data")
	}
}

func TestSync_ResultsKeepOrderAndPartialBatchWorks(t *testing.T) {
	e := newEnv(t)
	a := e.sale("UABY-20261210-0001", e.cashier)
	bad := e.sale("UABY-20261210-0002", e.cashier)
	bad.Subtotal = 1
	c := e.sale("UABY-20261210-0003", e.cashier)
	_, out, _ := e.post(e.token(e.cashier, models.RoleCashier, 1), e.req(a, bad, c))
	if len(out.Results) != 3 || out.Results[0].ID != a.ID || out.Results[1].ID != bad.ID || out.Results[2].ID != c.ID {
		t.Fatalf("urutan hasil salah: %+v", out.Results)
	}
	want(t, out.Results[0], statusCreated)
	want(t, out.Results[1], statusRejected)
	want(t, out.Results[2], statusCreated)
	if e.count(&models.Sale{}) != 2 || e.stock(e.p1) != 6 {
		t.Fatalf("sales=%d stok=%d, want 2 dan 6", e.count(&models.Sale{}), e.stock(e.p1))
	}
}

func TestSync_StockMayGoNegative(t *testing.T) {
	e := newEnv(t)
	s := e.sale("UABY-20261210-0001", e.cashier)
	s.Items[1].Qty, s.Items[1].LineTotal = 9, 144000 // Roti stok 5 -> -4
	s.Subtotal, s.Total, s.Discount = 36000+144000, 36000+144000, 0
	s.Paid, s.Change = 200000, 200000-180000
	s.Payments[0].Amount = 180000
	_, out, _ := e.post(e.token(e.cashier, models.RoleCashier, 1), e.req(s))
	want(t, out.Results[0], statusCreated)
	if e.stock(e.p2) != -4 {
		t.Fatalf("stok roti = %d, want -4 (penjualan fisik tidak boleh ditolak)", e.stock(e.p2))
	}
}

func TestSync_OtherCashierAndAdminCanSend(t *testing.T) {
	e := newEnv(t)
	// Kasir B mengirim transaksi kasir A (perangkat dipakai bergantian).
	s := e.sale("UABY-20261210-0001", e.cashier)
	_, out, _ := e.post(e.token(e.cashier2, models.RoleCashier, 1), e.req(s))
	want(t, out.Results[0], statusCreated)
	var got models.Sale
	e.db.First(&got, "id = ?", s.ID)
	if got.CashierID != e.cashier || got.SyncedBy != e.cashier2 {
		t.Fatalf("cashier=%s synced_by=%s", got.CashierID, got.SyncedBy)
	}
	// Admin juga boleh; kasir yang sudah nonaktif tetap dikenali.
	s2 := e.sale("UABY-20261210-0002", e.inactive)
	_, out, _ = e.post(e.token(e.admin, models.RoleAdmin, 1), e.req(s2))
	want(t, out.Results[0], statusCreated)
}

func TestSync_UnknownCashierRejected(t *testing.T) {
	e := newEnv(t)
	s := e.sale("UABY-20261210-0001", uuid.NewString())
	_, out, _ := e.post(e.token(e.cashier, models.RoleCashier, 1), e.req(s))
	want(t, out.Results[0], statusRejected)
	if e.count(&models.Sale{}) != 0 {
		t.Fatal("tidak boleh tersimpan")
	}
}

func TestSync_SoftDeletedProductStillAccepted(t *testing.T) {
	e := newEnv(t)
	s := e.sale("UABY-20261210-0001", e.cashier)
	s.Items = []itemInput{{ProductID: e.deleted, Barcode: "333", Name: "Lama", Qty: 1, UnitPrice: 1000, LineTotal: 1000}}
	s.Subtotal, s.Discount, s.Total, s.Paid, s.Change = 1000, 0, 1000, 1000, 0
	s.Payments = []paymentInput{{Method: "qris", Amount: 1000}}
	_, out, _ := e.post(e.token(e.cashier, models.RoleCashier, 1), e.req(s))
	want(t, out.Results[0], statusCreated)
	if e.stock(e.deleted) != 2 {
		t.Fatalf("stok produk terhapus = %d, want 2", e.stock(e.deleted))
	}
}

func TestSync_UnknownOrOtherStoreProductRejectedAtomically(t *testing.T) {
	e := newEnv(t)
	tok := e.token(e.cashier, models.RoleCashier, 1)

	s := e.sale("UABY-20261210-0001", e.cashier)
	s.Items[1].ProductID = e.other // produk toko lain
	_, out, _ := e.post(tok, e.req(s))
	want(t, out.Results[0], statusRejected)

	s2 := e.sale("UABY-20261210-0002", e.cashier)
	s2.Items[1].ProductID = uuid.NewString() // tidak ada
	_, out, _ = e.post(tok, e.req(s2))
	want(t, out.Results[0], statusRejected)

	if e.count(&models.Sale{}) != 0 || e.stock(e.p1) != 10 || e.stock(e.other) != 9 {
		t.Fatal("penolakan harus atomik: tidak ada sale, stok produk valid dan produk toko lain tidak berubah")
	}
}

func TestSync_ReceiptNumberCollisionRejected(t *testing.T) {
	e := newEnv(t)
	tok := e.token(e.cashier, models.RoleCashier, 1)
	a := e.sale("UABY-20261210-0001", e.cashier)
	b := e.sale("UABY-20261210-0001", e.cashier) // id beda, nomor sama
	_, out, _ := e.post(tok, e.req(a))
	want(t, out.Results[0], statusCreated)
	_, out, _ = e.post(tok, e.req(b))
	want(t, out.Results[0], statusRejected)
	if !strings.Contains(out.Results[0].Error, "Nomor struk") {
		t.Fatalf("pesan: %q", out.Results[0].Error)
	}
	if e.stock(e.p1) != 8 {
		t.Fatalf("stok = %d: transaksi yang ditolak tidak boleh mengurangi stok", e.stock(e.p1))
	}
}

func TestSync_SameReceiptNumberAllowedInAnotherStore(t *testing.T) {
	e := newEnv(t)
	otherUser := uuid.NewString()
	e.db.Create(&models.User{ID: otherUser, TenantID: 2, Username: "z", Name: "Z", Role: models.RoleCashier, PasswordHash: "x", Active: true})
	e.db.Create(&models.UserStore{UserID: otherUser, StoreID: 2})
	_, out, _ := e.post(e.token(e.cashier, models.RoleCashier, 1), e.req(e.sale("UABY-20261210-0001", e.cashier)))
	want(t, out.Results[0], statusCreated)

	s := e.sale("UABY-20261210-0001", otherUser)
	s.Items = []itemInput{{ProductID: e.other, Barcode: "111", Name: "X", Qty: 1, UnitPrice: 1000, LineTotal: 1000}}
	s.Subtotal, s.Discount, s.Total, s.Paid, s.Change = 1000, 0, 1000, 1000, 0
	s.Payments = []paymentInput{{Method: "transfer", Amount: 1000}}
	_, out, _ = e.post(e.token(otherUser, models.RoleCashier, 2), e.req(s))
	want(t, out.Results[0], statusCreated)
}

func TestSync_SaleIDOfAnotherStoreIsNotDuplicate(t *testing.T) {
	e := newEnv(t)
	otherUser := uuid.NewString()
	e.db.Create(&models.User{ID: otherUser, TenantID: 2, Username: "z", Name: "Z", Role: models.RoleCashier, PasswordHash: "x", Active: true})
	e.db.Create(&models.UserStore{UserID: otherUser, StoreID: 2})
	s := e.sale("UABY-20261210-0001", e.cashier)
	_, out, _ := e.post(e.token(e.cashier, models.RoleCashier, 1), e.req(s))
	want(t, out.Results[0], statusCreated)

	// Toko 2 mengirim id yang sama: bukan "duplicate" (itu bocor info), melainkan ditolak.
	s2 := s
	s2.CashierID, s2.ReceiptNo = otherUser, "UABY-20261210-0009"
	s2.Items = []itemInput{{ProductID: e.other, Barcode: "111", Name: "X", Qty: 1, UnitPrice: 1000, LineTotal: 1000}}
	s2.Subtotal, s2.Discount, s2.Total, s2.Paid, s2.Change = 1000, 0, 1000, 1000, 0
	s2.Payments = []paymentInput{{Method: "qris", Amount: 1000}}
	_, out, _ = e.post(e.token(otherUser, models.RoleCashier, 2), e.req(s2))
	want(t, out.Results[0], statusRejected)
	if e.stock(e.other) != 9 {
		t.Fatal("stok toko 2 tidak boleh berubah")
	}
}

func TestSync_RepeatedProductInPayloadIsAggregated(t *testing.T) {
	e := newEnv(t)
	s := e.sale("UABY-20261210-0001", e.cashier)
	s.Items = []itemInput{
		{ProductID: e.p1, Barcode: "111", Name: "Kopi", Qty: 2, UnitPrice: 18000, LineTotal: 36000},
		{ProductID: e.p1, Barcode: "111", Name: "Kopi", Qty: 3, UnitPrice: 18000, LineTotal: 54000},
	}
	s.Subtotal, s.Discount, s.Total, s.Paid, s.Change = 90000, 0, 90000, 90000, 0
	s.Payments = []paymentInput{{Method: "qris", Amount: 90000}}
	_, out, _ := e.post(e.token(e.cashier, models.RoleCashier, 1), e.req(s))
	want(t, out.Results[0], statusCreated)
	if e.stock(e.p1) != 5 {
		t.Fatalf("stok = %d, want 5", e.stock(e.p1))
	}
	if e.count(&models.StockMovement{}) != 1 {
		t.Fatalf("harus satu baris kartu stok per produk, got %d", e.count(&models.StockMovement{}))
	}
}

func TestSync_RequestLevelErrors(t *testing.T) {
	e := newEnv(t)
	tok := e.token(e.cashier, models.RoleCashier, 1)
	s := e.sale("UABY-20261210-0001", e.cashier)

	if code, _, _ := e.post("", e.req(s)); code != 401 {
		t.Fatalf("tanpa token: %d, want 401", code)
	}
	if code, _, _ := e.post(tok, syncRequest{DeviceID: "", Sales: []saleInput{s}}); code != 400 {
		t.Fatalf("device_id kosong: %d, want 400", code)
	}
	if code, _, _ := e.post(tok, syncRequest{DeviceID: strings.Repeat("A", 17), Sales: []saleInput{s}}); code != 400 {
		t.Fatalf("device_id panjang: %d, want 400", code)
	}
	if code, _, _ := e.post(tok, e.req()); code != 400 {
		t.Fatalf("sales kosong: %d, want 400", code)
	}
	many := make([]saleInput, maxSalesPerRequest+1)
	if code, _, _ := e.post(tok, syncRequest{DeviceID: "UABY", Sales: many}); code != 400 {
		t.Fatalf(">100 transaksi: %d, want 400", code)
	}
	if code, _, _ := e.post(tok, map[string]any{"device_id": "UABY", "sales": []any{}, "rahasia": 1}); code != 400 {
		t.Fatalf("field tak dikenal: %d, want 400", code)
	}
	if e.count(&models.Sale{}) != 0 {
		t.Fatal("tidak ada yang boleh tersimpan")
	}
}
