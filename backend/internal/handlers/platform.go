package handlers

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	log "github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"kasirgesit/internal/audit"
	"kasirgesit/internal/features"
	"kasirgesit/internal/httpx"
	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
	"kasirgesit/internal/ratelimit"
	"kasirgesit/internal/tenancy"
)

// Platform = konsol pengelola Kasirgesit: login, katalog fitur, dan pengelolaan tenant.
type Platform struct {
	DB         *gorm.DB
	Secret     []byte
	TrustProxy bool
	// OnChange dipanggil setelah status/fitur tenant berubah (mengosongkan cache TenantGuard).
	OnChange func()
	limiter  *loginLimiter
	guard    *ratelimit.LoginGuard
}

func NewPlatform(db *gorm.DB, secret []byte) *Platform {
	return &Platform{DB: db, Secret: secret, limiter: newLoginLimiter(5, time.Minute), guard: ratelimit.NewLoginGuard()}
}

func (p *Platform) changed() {
	if p.OnChange != nil {
		p.OnChange()
	}
}

type platformLogin struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (p *Platform) Login(w http.ResponseWriter, r *http.Request) {
	var req platformLogin
	if !httpx.Decode(w, r, &req) {
		return
	}
	req.Username = strings.ToLower(strings.TrimSpace(req.Username))
	if len(req.Username) > maxLoginField {
		httpx.Error(w, http.StatusBadRequest, "Nama pengguna terlalu panjang. Periksa isian Anda lalu coba lagi.")
		return
	}
	ip := clientIP(r, p.TrustProxy)
	account := "platform|" + req.Username
	key := account + "|" + ip
	ok, _ := p.limiter.reserve(key)
	if !ok {
		httpx.Error(w, http.StatusTooManyRequests, "Terlalu banyak percobaan masuk. Tunggu 1 menit lalu coba lagi.")
		return
	}
	if blocked, wait := p.guard.Blocked(account, ip); blocked {
		p.limiter.release(key)
		log.WithFields(log.Fields{"account": account, "ip": ip}).Warn("login platform ditolak: bucket kegagalan akun habis")
		middleware.RetryAfter(w, wait, "Terlalu banyak percobaan masuk ke akun ini. Tunggu sebentar lalu coba lagi.")
		return
	}
	var u models.PlatformUser
	uerr := p.DB.Where("username = ? AND active = ?", req.Username, true).First(&u).Error
	hash := dummyHash
	if uerr == nil {
		hash = []byte(u.PasswordHash)
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(req.Password)) != nil || uerr != nil {
		p.guard.Fail(account)
		log.WithFields(log.Fields{"account": account, "ip": ip}).Warn("login platform gagal")
		httpx.Error(w, http.StatusUnauthorized, "Nama pengguna atau kata sandi salah. Periksa lalu coba masuk lagi.")
		return
	}
	p.limiter.reset(key)
	p.guard.Success(account, ip)
	claims := middleware.Claims{
		Role: "platform",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.ID,
			Audience:  jwt.ClaimStrings{middleware.AudPlatform},
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenTTL)),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(p.Secret)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal membuat sesi. Coba lagi.")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  map[string]string{"id": u.ID, "username": u.Username, "name": u.Name},
	})
}

func (p *Platform) Features(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, map[string]any{"features": features.Catalog, "presets": features.Presets})
}

type tenantRow struct {
	models.Tenant
	StoreCount int `json:"store_count"`
	UserCount  int `json:"user_count"`
	// ActiveUserCount: pengguna aktif (yang dihitung terhadap max_users, tahap 23).
	ActiveUserCount int `json:"active_user_count"`
	// Status langganan (tahap 24), dihitung server: none|active|expiring|grace|expired.
	SubscriptionState string `json:"subscription_state"`
	DaysLeft          *int   `json:"days_left"`
}

func fillSubscription(rows []tenantRow) {
	now := time.Now()
	for i := range rows {
		rows[i].SubscriptionState, rows[i].DaysLeft = tenancy.SubscriptionState(rows[i].SubscriptionEnd, now)
	}
}

func (p *Platform) rows(where string, args ...any) ([]tenantRow, error) {
	rows := []tenantRow{}
	q := p.DB.Table("tenants t").Select(`t.*,
		(SELECT COUNT(*) FROM stores s WHERE s.tenant_id = t.id) AS store_count,
		(SELECT COUNT(*) FROM users u WHERE u.tenant_id = t.id) AS user_count,
		(SELECT COUNT(*) FROM users u WHERE u.tenant_id = t.id AND u.active = true) AS active_user_count`)
	if where != "" {
		q = q.Where(where, args...)
	}
	err := q.Order("t.id ASC").Scan(&rows).Error
	fillSubscription(rows)
	return rows, err
}

func (p *Platform) ListTenants(w http.ResponseWriter, r *http.Request) {
	rows, err := p.rows("")
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal memuat usaha. Coba lagi.")
		return
	}
	httpx.JSON(w, http.StatusOK, rows)
}

type createTenantInput struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	BusinessType  string `json:"business_type"`
	StoreName     string `json:"store_name"`
	OwnerUsername string `json:"owner_username"`
	OwnerName     string `json:"owner_name"`
	OwnerPassword string `json:"owner_password"`
	MaxStores     *int   `json:"max_stores"`
	MaxUsers      *int   `json:"max_users"`
}

func (p *Platform) CreateTenant(w http.ResponseWriter, r *http.Request) {
	var in createTenantInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	maxStores, maxUsers := 1, 5
	if in.MaxStores != nil {
		maxStores = *in.MaxStores
	}
	if in.MaxUsers != nil {
		maxUsers = *in.MaxUsers
	}
	t, _, _, err := tenancy.CreateTenant(p.DB, tenancy.NewTenant{
		Code: in.Code, Name: in.Name, BusinessType: in.BusinessType, StoreName: in.StoreName,
		OwnerUsername: in.OwnerUsername, OwnerName: in.OwnerName, OwnerPassword: in.OwnerPassword,
		MaxStores: maxStores, MaxUsers: maxUsers,
	})
	var ve tenancy.ValidationError
	switch {
	case errors.As(err, &ve):
		httpx.Error(w, http.StatusUnprocessableEntity, ve.Error())
	case errors.Is(err, tenancy.ErrCodeTaken):
		httpx.Error(w, http.StatusConflict, "Kode usaha sudah dipakai. Pilih kode lain.")
	case err != nil:
		httpx.Error(w, http.StatusInternalServerError, "Gagal membuat usaha. Coba lagi.")
	default:
		rows, err := p.rows("t.id = ?", t.ID)
		if err != nil || len(rows) == 0 {
			httpx.JSON(w, http.StatusCreated, t)
			return
		}
		httpx.JSON(w, http.StatusCreated, rows[0])
	}
}

type tenantDetail struct {
	tenantRow
	Stores   []models.Store `json:"stores"`
	Features []string       `json:"features"`
	Users    []tenantUser   `json:"users"`
}

// tenantUser: akun pengguna tenant untuk konsol platform (tanpa hash sandi dan tanpa data transaksi).
type tenantUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Active   bool   `json:"active"`
}

func (p *Platform) detail(id string) (*tenantDetail, error) {
	n, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return nil, gorm.ErrRecordNotFound
	}
	rows, err := p.rows("t.id = ?", uint(n))
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	d := &tenantDetail{tenantRow: rows[0], Stores: []models.Store{}}
	if err := p.DB.Where("tenant_id = ?", d.ID).Order("id ASC").Find(&d.Stores).Error; err != nil {
		return nil, err
	}
	d.Users = []tenantUser{}
	if err := p.DB.Model(&models.User{}).Select("id", "username", "name", "role", "active").Where("tenant_id = ?", d.ID).
		Order("CASE role WHEN 'owner' THEN 0 WHEN 'admin' THEN 1 ELSE 2 END, LOWER(name), username").Scan(&d.Users).Error; err != nil {
		return nil, err
	}
	d.Features, err = tenancy.Features(p.DB, d.ID)
	return d, err
}

func (p *Platform) GetTenant(w http.ResponseWriter, r *http.Request) {
	d, err := p.detail(r.PathValue("id"))
	if err != nil {
		notFoundOrFail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, d)
}

type updateTenantInput struct {
	Name      string `json:"name"`
	Status    string `json:"status"`
	MaxStores int    `json:"max_stores"`
	MaxUsers  int    `json:"max_users"`
	// Langganan (tahap 24): nil = tidak diubah.
	Plan              *string `json:"plan"`
	SubscriptionStart *string `json:"subscription_start"`
	SubscriptionEnd   *string `json:"subscription_end"`
}

// subscriptionChange memvalidasi perubahan langganan terhadap nilai saat ini; pesan galat bila tidak sah.
func subscriptionChange(in updateTenantInput, t *models.Tenant) (plan, start, end string, changed bool, msg string) {
	plan, start, end = t.Plan, t.SubscriptionStart, t.SubscriptionEnd
	if in.Plan == nil && in.SubscriptionStart == nil && in.SubscriptionEnd == nil {
		return plan, start, end, false, ""
	}
	if in.Plan != nil {
		plan = *in.Plan
	}
	if in.SubscriptionStart != nil {
		start = *in.SubscriptionStart
	}
	if in.SubscriptionEnd != nil {
		end = *in.SubscriptionEnd
	}
	switch {
	case plan != "" && plan != "monthly" && plan != "yearly":
		return "", "", "", false, "Paket harus kosong (tanpa batas), monthly, atau yearly."
	case plan == "" && (start != "" || end != ""):
		return "", "", "", false, "Pilih paket Bulanan atau Tahunan bila tanggal langganan diisi, atau kosongkan kedua tanggal untuk tanpa batas."
	case plan != "" && (start == "" || end == ""):
		return "", "", "", false, "Tanggal mulai dan tanggal berakhir langganan wajib diisi."
	case plan != "" && (!tenancy.ValidDate(start) || !tenancy.ValidDate(end)):
		return "", "", "", false, "Format tanggal langganan harus TTTT-BB-HH, misalnya 2026-12-31."
	case plan != "" && end < start:
		return "", "", "", false, "Tanggal berakhir tidak boleh sebelum tanggal mulai."
	}
	return plan, start, end, plan != t.Plan || start != t.SubscriptionStart || end != t.SubscriptionEnd, ""
}

func (p *Platform) UpdateTenant(w http.ResponseWriter, r *http.Request) {
	var in updateTenantInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	switch {
	case in.Name == "":
		httpx.Error(w, http.StatusUnprocessableEntity, "Nama usaha wajib diisi.")
		return
	case utf8.RuneCountInString(in.Name) > 100:
		httpx.Error(w, http.StatusUnprocessableEntity, "Nama usaha maksimal 100 karakter. Persingkat namanya.")
		return
	case in.Status != models.TenantActive && in.Status != models.TenantSuspended:
		httpx.Error(w, http.StatusUnprocessableEntity, "Status harus active atau suspended.")
		return
	case in.MaxStores < 0 || in.MaxUsers < 0:
		httpx.Error(w, http.StatusUnprocessableEntity, "Batas toko dan pengguna tidak boleh minus.")
		return
	}
	var t models.Tenant
	if id, err := strconv.ParseUint(r.PathValue("id"), 10, 32); err != nil {
		notFoundOrFail(w, gorm.ErrRecordNotFound)
		return
	} else if err := p.DB.First(&t, uint(id)).Error; err != nil {
		notFoundOrFail(w, err)
		return
	}
	plan, start, end, subChanged, msg := subscriptionChange(in, &t)
	if msg != "" {
		httpx.Error(w, http.StatusUnprocessableEntity, msg)
		return
	}
	oldEnd := t.SubscriptionEnd
	err := p.DB.Transaction(func(tx *gorm.DB) error {
		upd := map[string]any{"name": in.Name, "status": in.Status}
		if subChanged {
			upd["plan"], upd["subscription_start"], upd["subscription_end"] = plan, start, end
		}
		if err := tx.Model(&t).Updates(upd).Error; err != nil {
			return err
		}
		return tenancy.SetLimits(tx, &t, in.MaxStores, in.MaxUsers)
	})
	if err != nil {
		saveFailed(w, err)
		return
	}
	p.changed()
	if subChanged {
		if c, ok := middleware.FromContext(r.Context()); ok {
			var by string
			_ = p.DB.Model(&models.PlatformUser{}).Select("name").Where("id = ?", c.Subject).Scan(&by).Error
			sum := "Langganan diatur oleh pengelola platform " + by + ": tanpa batas."
			if plan != "" {
				sum = fmt.Sprintf("Langganan diatur oleh pengelola platform %s: paket %s, %s sampai %s (sebelumnya berakhir %s).", by, plan, start, end, orDash(oldEnd))
			}
			_, _ = audit.RecordAs(p.DB, audit.Actor{TenantID: t.ID, StoreID: 0, UserID: c.Subject, Role: "platform"}, audit.Entry{
				Action: audit.SubscriptionUpdate, EntityType: "tenant", EntityID: strconv.Itoa(int(t.ID)), Summary: sum,
			}, nil)
		}
	}
	d, err := p.detail(strconv.Itoa(int(t.ID)))
	if err != nil {
		notFoundOrFail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, d)
}

type tenantFeaturesInput struct {
	Features []string `json:"features"`
}

func (p *Platform) SetTenantFeatures(w http.ResponseWriter, r *http.Request) {
	var in tenantFeaturesInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	for _, k := range in.Features {
		if !features.IsModule(k) {
			httpx.Error(w, http.StatusUnprocessableEntity, "Fitur \""+k+"\" tidak dikenal atau merupakan fitur inti yang selalu aktif.")
			return
		}
	}
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 32)
	if err != nil {
		notFoundOrFail(w, gorm.ErrRecordNotFound)
		return
	}
	var t models.Tenant
	if err := p.DB.First(&t, uint(id)).Error; err != nil {
		notFoundOrFail(w, err)
		return
	}
	if err := p.DB.Transaction(func(tx *gorm.DB) error { return tenancy.SetFeatures(tx, t.ID, in.Features) }); err != nil {
		saveFailed(w, err)
		return
	}
	p.changed()
	keys, err := tenancy.Features(p.DB, t.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal memuat fitur. Coba lagi.")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"features": keys})
}

// Alfabet sandi sementara: tanpa karakter yang mudah tertukar (0 O o 1 l I).
const tempPasswordAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789"

// randomString membuat string acak dari alphabet dengan crypto/rand (tanpa bias modulo).
func randomString(alphabet string, n int) (string, error) {
	out := make([]byte, n)
	max := big.NewInt(int64(len(alphabet)))
	for i := range out {
		v, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		out[i] = alphabet[v.Int64()]
	}
	return string(out), nil
}

// tempPassword: kasir mendapat PIN 6 angka, owner/admin sandi 12 karakter.
func tempPassword(role string) (string, error) {
	if role == models.RoleCashier {
		return randomString("0123456789", 6)
	}
	return randomString(tempPasswordAlphabet, 12)
}

// ResetUserPassword mengatur ulang sandi pengguna tenant yang lupa (tahap 23). Sandi sementara dibuat server,
// dikembalikan sekali, dan semua sesi pengguna dicabut. Kontrak: api.md.
func (p *Platform) ResetUserPassword(w http.ResponseWriter, r *http.Request) {
	tid, err := strconv.ParseUint(r.PathValue("id"), 10, 32)
	userID := r.PathValue("user_id")
	if err != nil || !validUUID(userID) {
		notFoundOrFail(w, gorm.ErrRecordNotFound)
		return
	}
	var t models.Tenant
	if err := p.DB.First(&t, uint(tid)).Error; err != nil {
		notFoundOrFail(w, err)
		return
	}
	var u models.User
	if err := p.DB.Where("id = ? AND tenant_id = ?", userID, t.ID).First(&u).Error; err != nil {
		notFoundOrFail(w, err)
		return
	}
	if !u.Active {
		httpx.Error(w, http.StatusConflict, "Pengguna ini nonaktif. Aktifkan dulu lewat halaman Pengguna milik owner, lalu atur ulang sandinya.")
		return
	}
	pw, err := tempPassword(u.Role)
	if err != nil {
		log.Errorf("platform: reset sandi: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		log.Errorf("platform: reset sandi: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
		return
	}
	err = p.DB.Model(&models.User{}).Where("id = ? AND tenant_id = ?", u.ID, t.ID).
		Updates(map[string]any{"password_hash": string(hash), "token_version": gorm.Expr("token_version + 1"), "updated_at": time.Now()}).Error
	if err != nil {
		log.Errorf("platform: reset sandi: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
		return
	}
	p.changed() // kosongkan cache TenantGuard: token lama ditolak seketika
	if c, ok := middleware.FromContext(r.Context()); ok {
		var by string
		_ = p.DB.Model(&models.PlatformUser{}).Select("name").Where("id = ?", c.Subject).Scan(&by).Error
		_, _ = audit.RecordAs(p.DB, audit.Actor{TenantID: t.ID, StoreID: 0, UserID: c.Subject, Role: "platform"}, audit.Entry{
			Action: audit.PasswordReset, EntityType: "user", EntityID: u.ID,
			Summary: fmt.Sprintf("Sandi %s (%s) diatur ulang oleh pengelola platform %s. Semua sesi pengguna dicabut.", u.Username, u.Role, by),
		}, nil)
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, http.StatusOK, map[string]string{"username": u.Username, "name": u.Name, "role": u.Role, "password": pw})
}
