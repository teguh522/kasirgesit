package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	log "github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"kasirgesit/internal/audit"
	"kasirgesit/internal/httpx"
	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
	"kasirgesit/internal/ratelimit"
	"kasirgesit/internal/tenancy"
)

const tokenTTL = 8 * time.Hour

// dummyHash dipakai agar waktu respons sama baik user ada maupun tidak.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)

type Auth struct {
	DB      *gorm.DB
	Secret  []byte
	limiter *loginLimiter
	guard   *ratelimit.LoginGuard // bucket kegagalan per akun (tahap 19)
	// TrustProxy: ambil alamat klien dari X-Forwarded-For (hanya di belakang proxy tepercaya).
	TrustProxy bool
	// OnRevoke dipanggil setelah versi sesi pengguna naik (mengosongkan cache TenantGuard).
	OnRevoke func()
}

// revokeSessions menaikkan versi sesi pengguna (semua token lamanya ditolak) dan mengembalikan nilai terbaru.
func revokeSessions(db *gorm.DB, userID string, onRevoke func()) (int, error) {
	if err := db.Model(&models.User{}).Where("id = ?", userID).
		UpdateColumn("token_version", gorm.Expr("token_version + 1")).Error; err != nil {
		return 0, err
	}
	var u models.User
	if err := db.Select("id", "token_version").Where("id = ?", userID).First(&u).Error; err != nil {
		return 0, err
	}
	if onRevoke != nil {
		onRevoke()
	}
	return u.TokenVersion, nil
}

func NewAuth(db *gorm.DB, secret []byte) *Auth {
	return &Auth{DB: db, Secret: secret, limiter: newLoginLimiter(5, time.Minute), guard: ratelimit.NewLoginGuard()}
}

type loginRequest struct {
	TenantCode string `json:"tenant_code"`
	Username   string `json:"username"`
	Password   string `json:"password"` // password admin/owner atau PIN kasir
}

// storeBrief = ringkasan toko yang boleh diakses pengguna.
type storeBrief struct {
	ID      uint   `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
}

type tenantBrief struct {
	ID           uint   `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	BusinessType string `json:"business_type"`
}

// sessionResponse dipakai login dan GET /api/me (login menambah token).
type sessionResponse struct {
	Token         string       `json:"token,omitempty"`
	User          models.User  `json:"user"`
	Tenant        tenantBrief  `json:"tenant"`
	Stores        []storeBrief `json:"stores"`
	ActiveStoreID uint         `json:"active_store_id"`
	Features      []string     `json:"features"`
	Subscription  subBrief     `json:"subscription"`
}

// subBrief = langganan tenant untuk banner di klien (tahap 24).
type subBrief struct {
	Plan  string `json:"plan"`
	Start string `json:"start"`
	End   string `json:"end"`
}

// buildSession menyusun jawaban sesi untuk pengguna dan toko aktif. ok=false bila pengguna
// tidak punya akses ke toko aktif yang diminta (storeID 0 = pilih toko pertama).
func (a *Auth) buildSession(u *models.User, t *models.Tenant, storeID uint) (*sessionResponse, bool, error) {
	stores, err := tenancy.StoresFor(a.DB, u)
	if err != nil {
		return nil, false, err
	}
	brief := make([]storeBrief, 0, len(stores))
	active := uint(0)
	for _, s := range stores {
		brief = append(brief, storeBrief{ID: s.ID, Name: s.Name, Address: s.Address})
		if s.ID == storeID || (storeID == 0 && active == 0) {
			active = s.ID
		}
	}
	if active == 0 {
		return nil, false, nil
	}
	feats, err := tenancy.Features(a.DB, t.ID)
	if err != nil {
		return nil, false, err
	}
	return &sessionResponse{
		User: *u, Tenant: tenantBrief{ID: t.ID, Code: t.Code, Name: t.Name, BusinessType: t.BusinessType},
		Stores: brief, ActiveStoreID: active, Features: feats,
		Subscription: subBrief{Plan: t.Plan, Start: t.SubscriptionStart, End: t.SubscriptionEnd},
	}, true, nil
}

// maxLoginField membatasi kode usaha dan username pada login agar tidak menjadi kunci pembatas/log berukuran besar.
const maxLoginField = 64

func (a *Auth) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !httpx.Decode(w, r, &req) {
		return
	}
	req.Username = strings.ToLower(strings.TrimSpace(req.Username))
	req.TenantCode = strings.ToLower(strings.TrimSpace(req.TenantCode))
	if req.TenantCode == "" {
		httpx.Error(w, http.StatusBadRequest, "Isi kode usaha Anda.")
		return
	}
	if len(req.TenantCode) > maxLoginField || len(req.Username) > maxLoginField {
		httpx.Error(w, http.StatusBadRequest, "Kode usaha atau nama pengguna terlalu panjang. Periksa isian Anda lalu coba lagi.")
		return
	}
	ip := clientIP(r, a.TrustProxy)
	account := req.TenantCode + "|" + req.Username
	key := account + "|" + ip
	ok, lockedNow := a.limiter.reserve(key)
	if !ok {
		httpx.Error(w, http.StatusTooManyRequests, "Terlalu banyak percobaan masuk. Tunggu 1 menit lalu coba lagi.")
		return
	}
	if blocked, wait := a.guard.Blocked(account, ip); blocked {
		a.limiter.release(key)
		log.WithFields(log.Fields{"account": account, "ip": ip}).Warn("login ditolak: bucket kegagalan akun habis (kemungkinan tebakan sandi dari banyak IP)")
		middleware.RetryAfter(w, wait, "Terlalu banyak percobaan masuk ke akun ini. Tunggu sebentar lalu coba lagi.")
		return
	}

	// Kode usaha tidak dikenal, pengguna tidak ada, dan sandi salah memberi pesan dan waktu yang sama.
	var t models.Tenant
	var u models.User
	terr := a.DB.Where("code = ?", req.TenantCode).First(&t).Error
	uerr := gorm.ErrRecordNotFound
	if terr == nil {
		uerr = a.DB.Where("tenant_id = ? AND username = ? AND active = ?", t.ID, req.Username, true).First(&u).Error
	}
	hash := dummyHash
	if uerr == nil {
		hash = []byte(u.PasswordHash)
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(req.Password)) != nil || uerr != nil {
		a.guard.Fail(account) // slot pembatas sudah dipesan di reserve
		// Hanya kegagalan yang mengunci akun (ke-5) dicatat, dan hanya bila pengguna dikenal.
		if uerr == nil && lockedNow {
			log.WithFields(log.Fields{"account": account, "ip": ip}).Warn("akun terkunci 1 menit setelah 5 kali salah sandi")
			audit.RecordAs(a.DB, audit.Actor{TenantID: u.TenantID, UserID: u.ID, Role: u.Role}, audit.Entry{
				Action: audit.LoginLocked, EntityType: "user", EntityID: u.ID,
				Summary: "Akun terkunci 1 menit setelah 5 kali salah sandi dari " + clientIP(r, a.TrustProxy) + ".",
			}, nil)
		}
		httpx.Error(w, http.StatusUnauthorized, "Kode usaha, nama pengguna, atau kata sandi salah. Periksa lalu coba masuk lagi.")
		return
	}
	a.limiter.reset(key)
	a.guard.Success(account, ip)

	if t.Status != models.TenantActive {
		httpx.Error(w, http.StatusForbidden, "Akun usaha Anda ditangguhkan. Hubungi Kasirgesit.")
		return
	}
	if tenancy.SubscriptionBlocked(&t, time.Now()) {
		httpx.Error(w, http.StatusForbidden, tenancy.ExpiredMessage)
		return
	}
	sess, ok, err := a.buildSession(&u, &t, 0)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal membuat sesi. Coba lagi.")
		return
	}
	if !ok {
		httpx.Error(w, http.StatusForbidden, "Akun Anda belum punya toko aktif. Hubungi pemilik usaha.")
		return
	}
	token, err := a.issueToken(&u, sess.ActiveStoreID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal membuat sesi. Coba lagi.")
		return
	}
	sess.Token = token
	audit.RecordAs(a.DB, audit.Actor{TenantID: u.TenantID, StoreID: sess.ActiveStoreID, UserID: u.ID, Role: u.Role}, audit.Entry{
		Action: audit.Login, EntityType: "user", EntityID: u.ID,
		Summary: "Masuk dari " + clientIP(r, a.TrustProxy) + ".",
	}, nil)
	httpx.JSON(w, http.StatusOK, sess)
}

func (a *Auth) issueToken(u *models.User, storeID uint) (string, error) {
	claims := middleware.Claims{
		TenantID:     u.TenantID,
		StoreID:      storeID,
		Role:         u.Role,
		TokenVersion: u.TokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.ID,
			Audience:  jwt.ClaimStrings{middleware.AudTenant},
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenTTL)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(a.Secret)
}

type switchStoreRequest struct {
	StoreID uint `json:"store_id"`
}

// SwitchStore menerbitkan token baru untuk toko lain yang boleh diakses pengguna. Dipasang tanpa
// TenantGuard supaya pengguna yang tokonya baru dinonaktifkan tetap bisa pindah; status tenant diperiksa di sini.
func (a *Auth) SwitchStore(w http.ResponseWriter, r *http.Request) {
	c, _ := middleware.FromContext(r.Context())
	var req switchStoreRequest
	if !httpx.Decode(w, r, &req) {
		return
	}
	var u models.User
	var t models.Tenant
	if err := a.DB.Where("id = ? AND tenant_id = ? AND active = ?", c.Subject, c.TenantID, true).First(&u).Error; err != nil {
		httpx.Error(w, http.StatusUnauthorized, "Sesi berakhir. Silakan masuk lagi.")
		return
	}
	if u.TokenVersion != c.TokenVersion { // sesi dicabut (tahap 16); route ini tanpa TenantGuard
		httpx.Error(w, http.StatusUnauthorized, "Sesi berakhir. Silakan masuk lagi.")
		return
	}
	if err := a.DB.First(&t, c.TenantID).Error; err != nil {
		httpx.Error(w, http.StatusUnauthorized, "Sesi berakhir. Silakan masuk lagi.")
		return
	}
	if t.Status != models.TenantActive {
		httpx.Error(w, http.StatusForbidden, "Akun usaha Anda ditangguhkan. Hubungi Kasirgesit.")
		return
	}
	if tenancy.SubscriptionBlocked(&t, time.Now()) {
		httpx.Error(w, http.StatusForbidden, tenancy.ExpiredMessage)
		return
	}
	var n int64
	if err := a.DB.Model(&models.Store{}).Where("id = ? AND tenant_id = ?", req.StoreID, c.TenantID).Count(&n).Error; err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal berpindah toko. Coba lagi.")
		return
	}
	if n == 0 {
		httpx.Error(w, http.StatusNotFound, "Toko tidak ditemukan.")
		return
	}
	sess, ok, err := a.buildSession(&u, &t, req.StoreID)
	switch {
	case err != nil:
		httpx.Error(w, http.StatusInternalServerError, "Gagal berpindah toko. Coba lagi.")
		return
	case !ok || sess.ActiveStoreID != req.StoreID:
		httpx.Error(w, http.StatusForbidden, "Anda tidak punya akses ke toko ini atau toko sedang tidak aktif.")
		return
	}
	token, err := a.issueToken(&u, sess.ActiveStoreID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal berpindah toko. Coba lagi.")
		return
	}
	sess.Token = token
	httpx.JSON(w, http.StatusOK, sess)
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// ChangePassword mengganti sandi/PIN milik pengguna di token. Sandi lama wajib benar; salah sandi lama
// dihitung pada pembatas yang sama dengan login (kunci terpisah agar tidak saling mereset).
func (a *Auth) ChangePassword(w http.ResponseWriter, r *http.Request) {
	c, _ := middleware.FromContext(r.Context())
	var req changePasswordRequest
	if !httpx.Decode(w, r, &req) {
		return
	}
	var u models.User
	if err := a.DB.Where("id = ? AND tenant_id = ? AND active = ?", c.Subject, c.TenantID, true).First(&u).Error; err != nil {
		httpx.Error(w, http.StatusUnauthorized, "Sesi berakhir. Silakan masuk lagi.")
		return
	}
	key := "ganti|" + strconv.FormatUint(uint64(u.TenantID), 10) + "|" + u.Username + "|" + clientIP(r, a.TrustProxy)
	if ok, _ := a.limiter.reserve(key); !ok {
		httpx.Error(w, http.StatusTooManyRequests, "Terlalu banyak percobaan. Tunggu 1 menit lalu coba lagi.")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.CurrentPassword)) != nil {
		httpx.Error(w, http.StatusUnauthorized, "Sandi saat ini salah. Periksa lalu coba lagi.")
		return
	}
	a.limiter.reset(key)

	switch {
	case u.Role == models.RoleCashier && len(req.NewPassword) < 6:
		httpx.Error(w, http.StatusUnprocessableEntity, "PIN baru minimal 6 karakter.")
		return
	case u.Role != models.RoleCashier && len(req.NewPassword) < 8:
		httpx.Error(w, http.StatusUnprocessableEntity, "Kata sandi baru minimal 8 karakter.")
		return
	case len(req.NewPassword) > 72:
		httpx.Error(w, http.StatusUnprocessableEntity, "Sandi baru terlalu panjang. Gunakan paling banyak 72 karakter.")
		return
	case req.NewPassword == req.CurrentPassword:
		httpx.Error(w, http.StatusUnprocessableEntity, "Sandi baru harus berbeda dari sandi saat ini.")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal menyimpan sandi baru. Coba lagi.")
		return
	}
	if err := a.DB.Model(&models.User{}).Where("id = ?", u.ID).Update("password_hash", string(hash)).Error; err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal menyimpan sandi baru. Coba lagi.")
		return
	}
	audit.Record(a.DB, r, audit.Entry{Action: audit.PasswordChange, EntityType: "user", EntityID: u.ID,
		Summary: "Mengganti sandi sendiri; sesi di perangkat lain dicabut."})
	a.replyFreshToken(w, &u, c.StoreID)
}

// replyFreshToken mencabut semua token pengguna lalu menjawab dengan token baru untuk perangkat ini.
func (a *Auth) replyFreshToken(w http.ResponseWriter, u *models.User, storeID uint) {
	v, err := revokeSessions(a.DB, u.ID, a.OnRevoke)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Sandi sudah disimpan, tetapi sesi gagal diperbarui. Masuk lagi untuk melanjutkan.")
		return
	}
	u.TokenVersion = v
	token, err := a.issueToken(u, storeID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Sandi sudah disimpan, tetapi sesi gagal diperbarui. Masuk lagi untuk melanjutkan.")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"token": token})
}

// LogoutAll mencabut semua token pengguna ini; perangkat yang meminta menerima token baru.
func (a *Auth) LogoutAll(w http.ResponseWriter, r *http.Request) {
	c, _ := middleware.FromContext(r.Context())
	var u models.User
	if err := a.DB.Where("id = ? AND tenant_id = ? AND active = ?", c.Subject, c.TenantID, true).First(&u).Error; err != nil {
		httpx.Error(w, http.StatusUnauthorized, "Sesi berakhir. Silakan masuk lagi.")
		return
	}
	audit.Record(a.DB, r, audit.Entry{Action: audit.LogoutAll, EntityType: "user", EntityID: u.ID,
		Summary: "Keluar dari semua perangkat lain."})
	a.replyFreshToken(w, &u, c.StoreID)
}

// Me mengembalikan sesi terkini (pengguna, tenant, toko, fitur) tanpa token baru.
func (a *Auth) Me(w http.ResponseWriter, r *http.Request) {
	c, _ := middleware.FromContext(r.Context())
	var u models.User
	if err := a.DB.Where("id = ? AND tenant_id = ? AND active = ?", c.Subject, c.TenantID, true).First(&u).Error; err != nil {
		httpx.Error(w, http.StatusUnauthorized, "Sesi berakhir. Silakan masuk lagi.")
		return
	}
	var t models.Tenant
	if err := a.DB.First(&t, c.TenantID).Error; err != nil {
		httpx.Error(w, http.StatusUnauthorized, "Sesi berakhir. Silakan masuk lagi.")
		return
	}
	sess, ok, err := a.buildSession(&u, &t, c.StoreID)
	switch {
	case err != nil:
		httpx.Error(w, http.StatusInternalServerError, "Gagal memuat sesi. Coba lagi.")
	case !ok || sess.ActiveStoreID != c.StoreID:
		httpx.Error(w, http.StatusForbidden, "Anda tidak lagi punya akses ke toko ini. Masuk lagi untuk memilih toko.")
	default:
		httpx.JSON(w, http.StatusOK, sess)
	}
}

// clientIP: secara bawaan hanya RemoteAddr (X-Forwarded-For bisa dipalsukan klien). Bila trustProxy,
// dipakai entri TERAKHIR X-Forwarded-For, yaitu yang ditambahkan proxy tepercaya kita sendiri.
func clientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			if ip := strings.TrimSpace(parts[len(parts)-1]); ip != "" {
				return ip
			}
		}
	}
	addr := r.RemoteAddr
	if i := strings.LastIndex(addr, ":"); i > 0 {
		return addr[:i]
	}
	return addr
}

// loginLimiter: batasi percobaan gagal per username+IP, penting untuk PIN pendek.
type loginLimiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	fails  map[string][]time.Time
	swept  time.Time
}

func newLoginLimiter(max int, window time.Duration) *loginLimiter {
	return &loginLimiter{max: max, window: window, fails: map[string][]time.Time{}}
}

func (l *loginLimiter) recent(key string) []time.Time {
	cutoff := time.Now().Add(-l.window)
	kept := l.fails[key][:0]
	for _, t := range l.fails[key] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		delete(l.fails, key)
		return nil
	}
	l.fails[key] = kept
	return kept
}

// reserve memesan satu slot percobaan secara atomik SEBELUM bcrypt berjalan, sehingga
// rentetan permintaan paralel tidak bisa melewati batas. ok=false bila batas sudah
// tercapai. lockedNow=true bila slot ini yang mencapai batas (percobaan ke-max).
// Login berhasil memanggil reset; jalur yang tidak jadi memeriksa sandi memanggil release.
func (l *loginLimiter) reserve(key string) (ok, lockedNow bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	// Sapu berkala kunci kedaluwarsa agar peta tidak tumbuh tanpa batas (tahap 19).
	if now := time.Now(); now.Sub(l.swept) >= l.window {
		l.swept = now
		for k := range l.fails {
			l.recent(k)
		}
	}
	cur := l.recent(key)
	if len(cur) >= l.max {
		return false, false
	}
	l.fails[key] = append(cur, time.Now())
	return true, len(cur)+1 >= l.max
}

// release mengembalikan slot terbaru bila percobaan tidak jadi memeriksa sandi.
func (l *loginLimiter) release(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	cur := l.recent(key)
	if len(cur) <= 1 {
		delete(l.fails, key)
		return
	}
	l.fails[key] = cur[:len(cur)-1]
}

func (l *loginLimiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.fails, key)
}
