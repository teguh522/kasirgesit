package middleware

import (
	"context"
	"fmt"
	"math"
	"net"
	"net/http"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"kasirgesit/internal/features"
	"kasirgesit/internal/httpx"
	"kasirgesit/internal/models"
	"kasirgesit/internal/ratelimit"
	"kasirgesit/internal/tenancy"
)

// Audiens token: token tenant dan token platform tidak saling berlaku.
const (
	AudTenant   = "tenant"
	AudPlatform = "platform"
)

type Claims struct {
	TenantID uint   `json:"tid"`
	StoreID  uint   `json:"sid"`
	Role     string `json:"role"`
	// TokenVersion (`tv`) harus sama dengan users.token_version; token lama tanpa `tv` berarti 0.
	TokenVersion int `json:"tv"`
	jwt.RegisteredClaims
}

type ctxKey struct{}

// FromContext mengambil klaim pengguna yang sudah diautentikasi.
func FromContext(ctx context.Context) (*Claims, bool) {
	c, ok := ctx.Value(ctxKey{}).(*Claims)
	return c, ok
}

type Func = func(http.Handler) http.Handler

func Chain(h http.Handler, mws ...Func) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

func Auth(secret []byte) Func {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok || raw == "" {
				httpx.Error(w, http.StatusUnauthorized, "Sesi berakhir. Silakan masuk lagi.")
				return
			}
			claims := &Claims{}
			tok, err := jwt.ParseWithClaims(raw, claims, func(*jwt.Token) (any, error) { return secret, nil },
				jwt.WithValidMethods([]string{"HS256"}), jwt.WithAudience(AudTenant), jwt.WithExpirationRequired())
			// Token lama (tanpa tid/aud) ditolak: pengguna harus masuk ulang dengan kode usaha.
			if err != nil || !tok.Valid || claims.TenantID == 0 || claims.StoreID == 0 {
				httpx.Error(w, http.StatusUnauthorized, "Sesi berakhir. Silakan masuk lagi.")
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, claims)))
		})
	}
}

// PlatformAuth menerima hanya token dengan audiens platform dan memastikan pengelolanya masih aktif.
func PlatformAuth(secret []byte, db *gorm.DB) Func {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			claims := &Claims{}
			var tok *jwt.Token
			var err error
			if ok && raw != "" {
				tok, err = jwt.ParseWithClaims(raw, claims, func(*jwt.Token) (any, error) { return secret, nil },
					jwt.WithValidMethods([]string{"HS256"}), jwt.WithAudience(AudPlatform), jwt.WithExpirationRequired())
			}
			if !ok || err != nil || tok == nil || !tok.Valid || claims.Subject == "" {
				httpx.Error(w, http.StatusUnauthorized, "Sesi berakhir. Silakan masuk lagi.")
				return
			}
			var n int64
			if err := db.Table("platform_users").Where("id = ? AND active = ?", claims.Subject, true).Count(&n).Error; err != nil || n == 0 {
				httpx.Error(w, http.StatusUnauthorized, "Sesi berakhir. Silakan masuk lagi.")
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, claims)))
		})
	}
}

// RequireRole harus dipasang setelah Auth.
func RequireRole(roles ...string) Func {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, ok := FromContext(r.Context())
			if !ok || !slices.Contains(roles, c.Role) {
				httpx.Error(w, http.StatusForbidden, "Anda tidak punya akses ke fitur ini. Hubungi admin.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

type tenancyKey struct{}

// Tenancy = keadaan tenant/toko yang sudah diperiksa TenantGuard untuk permintaan ini.
type Tenancy struct {
	TenantID uint
	StoreID  uint
	Features map[string]bool
}

// TenancyFromContext hanya terisi bila TenantGuard sudah berjalan.
func TenancyFromContext(ctx context.Context) (*Tenancy, bool) {
	t, ok := ctx.Value(tenancyKey{}).(*Tenancy)
	return t, ok
}

// TenantGuard memeriksa setiap permintaan bahwa tenant aktif dan toko di token milik tenant itu
// dan masih aktif. Hasil di-cache di memori selama ttl (0 = tanpa cache). Pasang setelah Auth.
type TenantGuard struct {
	DB  *gorm.DB
	TTL time.Duration
	mu  sync.Mutex
	c   map[[2]uint]*tenancy.Snapshot
	u   map[string]*userState
}

// userState: status dan versi sesi pengguna (tahap 16), di-cache seperti snapshot tenant.
type userState struct {
	Found    bool
	Active   bool
	Version  int
	LoadedAt time.Time
}

func NewTenantGuard(db *gorm.DB, ttl time.Duration) *TenantGuard {
	return &TenantGuard{DB: db, TTL: ttl, c: map[[2]uint]*tenancy.Snapshot{}, u: map[string]*userState{}}
}

// Invalidate membuang cache (dipakai tes dan saat data tenant diubah di proses yang sama).
func (g *TenantGuard) Invalidate() {
	g.mu.Lock()
	g.c = map[[2]uint]*tenancy.Snapshot{}
	g.u = map[string]*userState{}
	g.mu.Unlock()
}

func (g *TenantGuard) userState(tenantID uint, id string) (*userState, error) {
	key := fmt.Sprintf("%d|%s", tenantID, id)
	if g.TTL > 0 {
		g.mu.Lock()
		s, ok := g.u[key]
		g.mu.Unlock()
		if ok && time.Since(s.LoadedAt) < g.TTL {
			return s, nil
		}
	}
	if _, err := uuid.Parse(id); err != nil { // subjek bukan UUID: tidak mungkin pengguna sah
		return &userState{LoadedAt: time.Now()}, nil
	}
	var u models.User
	res := g.DB.Select("id", "active", "token_version").Where("id = ? AND tenant_id = ?", id, tenantID).Limit(1).Find(&u)
	if res.Error != nil {
		return nil, res.Error
	}
	s := &userState{Found: res.RowsAffected > 0, Active: u.Active, Version: u.TokenVersion, LoadedAt: time.Now()}
	if g.TTL > 0 {
		g.mu.Lock()
		g.u[key] = s
		g.mu.Unlock()
	}
	return s, nil
}

func (g *TenantGuard) snapshot(tenantID, storeID uint) (*tenancy.Snapshot, error) {
	key := [2]uint{tenantID, storeID}
	if g.TTL > 0 {
		g.mu.Lock()
		s, ok := g.c[key]
		g.mu.Unlock()
		if ok && time.Since(s.LoadedAt) < g.TTL {
			return s, nil
		}
	}
	s, err := tenancy.Load(g.DB, tenantID, storeID)
	if err != nil {
		return nil, err
	}
	if g.TTL > 0 {
		g.mu.Lock()
		g.c[key] = s
		g.mu.Unlock()
	}
	return s, nil
}

func (g *TenantGuard) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, ok := FromContext(r.Context())
		if !ok {
			httpx.Error(w, http.StatusUnauthorized, "Sesi berakhir. Silakan masuk lagi.")
			return
		}
		us, err := g.userState(c.TenantID, c.Subject)
		if err != nil {
			log.Errorf("tenant guard (pengguna): %v", err)
			httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
			return
		}
		if !us.Found || !us.Active || us.Version != c.TokenVersion {
			httpx.Error(w, http.StatusUnauthorized, "Sesi berakhir. Silakan masuk lagi.")
			return
		}
		snap, err := g.snapshot(c.TenantID, c.StoreID)
		switch {
		case err != nil:
			log.Errorf("tenant guard: %v", err)
			httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
			return
		case snap.Status == "":
			httpx.Error(w, http.StatusUnauthorized, "Sesi berakhir. Silakan masuk lagi.")
			return
		case snap.Status != models.TenantActive:
			httpx.Error(w, http.StatusForbidden, "Akun usaha Anda ditangguhkan. Hubungi Kasirgesit.")
			return
		case func() bool { s, _ := tenancy.SubscriptionState(snap.SubEnd, time.Now()); return s == tenancy.SubExpired }():
			httpx.Error(w, http.StatusForbidden, tenancy.ExpiredMessage)
			return
		case !snap.StoreOK:
			httpx.Error(w, http.StatusForbidden, "Toko ini tidak aktif atau tidak bisa diakses. Pilih toko lain atau hubungi pemilik usaha.")
			return
		}
		t := &Tenancy{TenantID: snap.TenantID, StoreID: snap.StoreID, Features: snap.Features}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), tenancyKey{}, t)))
	})
}

// RequireFeature menolak (403) bila modul tidak aktif untuk tenant. Fitur inti selalu lolos.
// Pasang setelah TenantGuard.Middleware.
func RequireFeature(key string) Func {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if features.IsCore(key) {
				next.ServeHTTP(w, r)
				return
			}
			t, ok := TenancyFromContext(r.Context())
			if !ok || !t.Features[key] {
				httpx.Error(w, http.StatusForbidden, "Fitur ini belum aktif untuk usaha Anda. Hubungi Kasirgesit.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func CORS(origins []string) Func {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if o := r.Header.Get("Origin"); o != "" && slices.Contains(origins, o) {
				h := w.Header()
				h.Set("Access-Control-Allow-Origin", o)
				h.Set("Vary", "Origin")
				h.Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
				h.Set("Access-Control-Allow-Headers", "Authorization,Content-Type")
				h.Set("Access-Control-Max-Age", "600")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		// Hanya metode, path (tanpa query), status, dan durasi: tanpa header, body, atau token.
		e := log.WithFields(log.Fields{"method": r.Method, "path": r.URL.Path, "status": sw.status,
			"ms": time.Since(start).Milliseconds(), "ip": remoteHost(r)})
		switch {
		case sw.status >= 500:
			e.Error("permintaan gagal di server")
		case sw.status == http.StatusTooManyRequests:
			e.Warn("permintaan ditolak pembatas laju")
		default:
			e.Info("permintaan")
		}
	})
}

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.WithFields(log.Fields{"method": r.Method, "path": r.URL.Path, "stack": string(debug.Stack())}).
					Errorf("panic: %v", rec)
				httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
	"font-src 'self' data:; connect-src 'self'; manifest-src 'self'; worker-src 'self'; " +
	"frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

// SecureHeaders memasang header keamanan standar pada semua jawaban. HSTS dipasang oleh proxy HTTPS.
func SecureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Content-Security-Policy", csp)
		next.ServeHTTP(w, r)
	})
}

// RetryAfter menulis 429 berbahasa Indonesia dengan header Retry-After (detik, minimal 1).
func RetryAfter(w http.ResponseWriter, wait time.Duration, msg string) {
	secs := int(math.Ceil(wait.Seconds()))
	if secs < 1 {
		secs = 1
	}
	w.Header().Set("Retry-After", strconv.Itoa(secs))
	httpx.Error(w, http.StatusTooManyRequests, msg)
}

// RateLimitUser membatasi laju per pengguna (klaim sub) dengan token bucket. Pasang SETELAH Auth.
// Kasir lain di alamat IP yang sama tidak terdampak. limiter nil atau nonaktif = lewati.
func RateLimitUser(l *ratelimit.Limiter) Func {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if c, ok := FromContext(r.Context()); ok && c.Subject != "" {
				if ok, wait := l.Take(c.Subject); !ok {
					RetryAfter(w, wait, "Terlalu banyak permintaan. Tunggu beberapa detik lalu coba lagi.")
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// TrustProxyHeaders: ambil alamat klien dari entri terakhir X-Forwarded-For (sama dengan pembatas login;
// hanya bila server di belakang proxy tepercaya). Diatur dari TRUSTED_PROXY di main.
var TrustProxyHeaders bool

// remoteHost: alamat klien untuk log sistem.
func remoteHost(r *http.Request) string {
	if TrustProxyHeaders {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			if ip := strings.TrimSpace(parts[len(parts)-1]); ip != "" {
				return ip
			}
		}
	}
	if h, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return h
	}
	return r.RemoteAddr
}
