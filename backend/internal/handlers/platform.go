package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	log "github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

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
	ip := clientIP(r, p.TrustProxy)
	account := "platform|" + req.Username
	key := account + "|" + ip
	if !p.limiter.allow(key) {
		httpx.Error(w, http.StatusTooManyRequests, "Terlalu banyak percobaan masuk. Tunggu 1 menit lalu coba lagi.")
		return
	}
	if blocked, wait := p.guard.Blocked(account, ip); blocked {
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
		p.limiter.fail(key)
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
}

func (p *Platform) rows(where string, args ...any) ([]tenantRow, error) {
	rows := []tenantRow{}
	q := p.DB.Table("tenants t").Select(`t.*,
		(SELECT COUNT(*) FROM stores s WHERE s.tenant_id = t.id) AS store_count,
		(SELECT COUNT(*) FROM users u WHERE u.tenant_id = t.id) AS user_count`)
	if where != "" {
		q = q.Where(where, args...)
	}
	return rows, q.Order("t.id ASC").Scan(&rows).Error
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
	err := p.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&t).Updates(map[string]any{"name": in.Name, "status": in.Status}).Error; err != nil {
			return err
		}
		return tenancy.SetLimits(tx, &t, in.MaxStores, in.MaxUsers)
	})
	if err != nil {
		saveFailed(w, err)
		return
	}
	p.changed()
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
