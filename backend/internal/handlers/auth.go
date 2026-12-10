package handlers

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"kasirgesit/internal/database"
	"kasirgesit/internal/httpx"
	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
)

const tokenTTL = 12 * time.Hour

// dummyHash dipakai agar waktu respons sama baik user ada maupun tidak.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)

type Auth struct {
	DB      *gorm.DB
	Secret  []byte
	limiter *loginLimiter
	// TrustProxy: ambil alamat klien dari X-Forwarded-For (hanya di belakang proxy tepercaya).
	TrustProxy bool
}

func NewAuth(db *gorm.DB, secret []byte) *Auth {
	return &Auth{DB: db, Secret: secret, limiter: newLoginLimiter(5, time.Minute)}
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"` // password admin atau PIN kasir
}

type loginResponse struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

func (a *Auth) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !httpx.Decode(w, r, &req) {
		return
	}
	req.Username = strings.ToLower(strings.TrimSpace(req.Username))
	key := req.Username + "|" + clientIP(r, a.TrustProxy)
	if !a.limiter.allow(key) {
		httpx.Error(w, http.StatusTooManyRequests, "Terlalu banyak percobaan masuk. Tunggu 1 menit lalu coba lagi.")
		return
	}

	var u models.User
	err := a.DB.Where("store_id = ? AND username = ? AND active = ?", database.DefaultStoreID, req.Username, true).First(&u).Error
	hash := dummyHash
	if err == nil {
		hash = []byte(u.PasswordHash)
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(req.Password)) != nil || err != nil {
		a.limiter.fail(key)
		httpx.Error(w, http.StatusUnauthorized, "Nama pengguna atau kata sandi salah. Periksa lalu coba lagi.")
		return
	}
	a.limiter.reset(key)

	claims := middleware.Claims{
		StoreID: u.StoreID,
		Role:    u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.ID,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenTTL)),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(a.Secret)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal membuat sesi. Coba lagi.")
		return
	}
	httpx.JSON(w, http.StatusOK, loginResponse{Token: token, User: u})
}

func (a *Auth) Me(w http.ResponseWriter, r *http.Request) {
	c, _ := middleware.FromContext(r.Context())
	var u models.User
	if err := a.DB.Where("id = ? AND active = ?", c.Subject, true).First(&u).Error; err != nil {
		httpx.Error(w, http.StatusUnauthorized, "Sesi berakhir. Silakan masuk lagi.")
		return
	}
	httpx.JSON(w, http.StatusOK, u)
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

func (l *loginLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recent(key)) < l.max
}

func (l *loginLimiter) fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.fails[key] = append(l.recent(key), time.Now())
}

func (l *loginLimiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.fails, key)
}
