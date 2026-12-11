// Package ratelimit berisi token bucket di memori proses (tahap 19, lihat doc/security.md).
// Bucket dikunci pada identitas sempit (pengguna, akun) agar satu pelaku yang dibatasi tidak
// memblokir pengguna lain yang berbagi alamat IP. Keadaan hilang saat restart.
package ratelimit

import (
	"math"
	"sync"
	"time"
)

type bucket struct {
	tokens float64
	last   time.Time
}

// Limiter: setiap kunci punya bucket berkapasitas burst yang terisi perSec token per detik.
type Limiter struct {
	mu        sync.Mutex
	burst     float64
	perSec    float64
	buckets   map[string]*bucket
	lastSweep time.Time
	now       func() time.Time
}

// New membuat Limiter; burst atau perSec <= 0 berarti nonaktif (semua diizinkan).
func New(burst int, perSec float64) *Limiter {
	return &Limiter{burst: float64(burst), perSec: perSec, buckets: map[string]*bucket{}, now: time.Now}
}

func (l *Limiter) disabled() bool { return l == nil || l.burst <= 0 || l.perSec <= 0 }

// refill mengisi ulang bucket menurut waktu lalu menyapu bucket yang sudah penuh (minimal tiap menit).
// Pemanggil memegang l.mu.
func (l *Limiter) refill(key string, now time.Time) *bucket {
	if now.Sub(l.lastSweep) >= time.Minute {
		l.lastSweep = now
		for k, b := range l.buckets {
			if b.tokens+now.Sub(b.last).Seconds()*l.perSec >= l.burst {
				delete(l.buckets, k)
			}
		}
	}
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
		return b
	}
	b.tokens = math.Min(l.burst, b.tokens+now.Sub(b.last).Seconds()*l.perSec)
	b.last = now
	return b
}

func (l *Limiter) wait(b *bucket) time.Duration {
	return time.Duration(math.Ceil((1-b.tokens)/l.perSec*1000)) * time.Millisecond
}

// Take mengambil satu token. Bila habis, ok=false dan retry = waktu sampai token berikutnya.
func (l *Limiter) Take(key string) (ok bool, retry time.Duration) {
	if l.disabled() {
		return true, 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.refill(key, l.now())
	if b.tokens < 1 {
		return false, l.wait(b)
	}
	b.tokens--
	return true, 0
}

// Peek memeriksa tanpa mengambil token.
func (l *Limiter) Peek(key string) (ok bool, retry time.Duration) {
	if l.disabled() {
		return true, 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.refill(key, l.now())
	if b.tokens < 1 {
		return false, l.wait(b)
	}
	return true, 0
}

// Spend mengambil satu token tanpa menolak (batas bawah 0).
func (l *Limiter) Spend(key string) {
	if l.disabled() {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.refill(key, l.now())
	b.tokens = math.Max(0, b.tokens-1)
}

// Len: jumlah bucket yang sedang disimpan (untuk tes).
func (l *Limiter) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.buckets)
}

// Known menyimpan pasangan yang pernah berhasil selama ttl, dibatasi max entri (tertua dibuang).
type Known struct {
	mu  sync.Mutex
	ttl time.Duration
	max int
	m   map[string]time.Time
	now func() time.Time
}

func NewKnown(ttl time.Duration, max int) *Known {
	return &Known{ttl: ttl, max: max, m: map[string]time.Time{}, now: time.Now}
}

func (k *Known) Has(key string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	t, ok := k.m[key]
	if ok && k.now().Sub(t) > k.ttl {
		delete(k.m, key)
		return false
	}
	return ok
}

func (k *Known) Add(key string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	now := k.now()
	if _, exists := k.m[key]; !exists && len(k.m) >= k.max {
		var oldestKey string
		var oldest time.Time
		for kk, t := range k.m {
			if now.Sub(t) > k.ttl {
				delete(k.m, kk)
			} else if oldestKey == "" || t.Before(oldest) {
				oldestKey, oldest = kk, t
			}
		}
		if len(k.m) >= k.max && oldestKey != "" {
			delete(k.m, oldestKey)
		}
	}
	k.m[key] = now
}

// LoginGuard: bucket kegagalan per akun (tanpa IP) untuk melawan penyerang yang berganti IP.
// IP yang pernah berhasil masuk ke akun itu dikecualikan agar akun tidak bisa dikunci orang luar.
type LoginGuard struct {
	fails *Limiter
	known *Known
}

// NewLoginGuard: kapasitas 20 kegagalan, isi ulang 1 per 10 detik, IP dikenal 30 hari (maks 50.000).
func NewLoginGuard() *LoginGuard {
	return &LoginGuard{fails: New(20, 0.1), known: NewKnown(30*24*time.Hour, 50000)}
}

// Blocked: apakah login untuk akun ini dari ip harus ditolak, dan berapa lama menunggu.
func (g *LoginGuard) Blocked(account, ip string) (bool, time.Duration) {
	if g.known.Has(account + "|" + ip) {
		return false, 0
	}
	ok, wait := g.fails.Peek(account)
	return !ok, wait
}

func (g *LoginGuard) Fail(account string) { g.fails.Spend(account) }

func (g *LoginGuard) Success(account, ip string) { g.known.Add(account + "|" + ip) }
