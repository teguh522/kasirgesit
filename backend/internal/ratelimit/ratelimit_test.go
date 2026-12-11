package ratelimit

import (
	"testing"
	"time"
)

func fake(l *Limiter, t *time.Time) { l.now = func() time.Time { return *t } }

func TestBucketBurstAndRefill(t *testing.T) {
	now := time.Unix(1000, 0)
	l := New(3, 1)
	fake(l, &now)
	for i := 0; i < 3; i++ {
		if ok, _ := l.Take("a"); !ok {
			t.Fatalf("token %d seharusnya ada", i)
		}
	}
	ok, wait := l.Take("a")
	if ok || wait != time.Second {
		t.Fatalf("habis: ok=%v wait=%v", ok, wait)
	}
	now = now.Add(1500 * time.Millisecond)
	if ok, _ := l.Take("a"); !ok {
		t.Fatal("setelah 1,5 dtk seharusnya ada 1 token")
	}
	if ok, _ := l.Take("a"); ok {
		t.Fatal("hanya 1 token terisi")
	}
}

func TestBucketsAreIndependent(t *testing.T) {
	now := time.Unix(1000, 0)
	l := New(1, 0.01)
	fake(l, &now)
	l.Take("kasir-1")
	if ok, _ := l.Take("kasir-1"); ok {
		t.Fatal("kasir-1 harus habis")
	}
	if ok, _ := l.Take("kasir-2"); !ok {
		t.Fatal("kasir-2 tidak boleh ikut terblokir")
	}
}

func TestDisabled(t *testing.T) {
	if ok, _ := New(0, 5).Take("x"); !ok {
		t.Fatal("burst 0 = nonaktif")
	}
	if ok, _ := New(5, 0).Take("x"); !ok {
		t.Fatal("perSec 0 = nonaktif")
	}
	var nilL *Limiter
	if ok, _ := nilL.Take("x"); !ok {
		t.Fatal("nil = nonaktif")
	}
}

func TestSweepDropsFullBuckets(t *testing.T) {
	now := time.Unix(1000, 0)
	l := New(2, 1)
	fake(l, &now)
	for i := 0; i < 100; i++ {
		l.Take(string(rune('a'+i%26)) + string(rune('A'+i/26)))
	}
	if l.Len() == 0 {
		t.Fatal("bucket seharusnya tersimpan")
	}
	now = now.Add(5 * time.Minute)
	l.Take("baru")
	if n := l.Len(); n != 1 {
		t.Fatalf("bucket penuh harus disapu, tersisa %d", n)
	}
}

func TestPeekDoesNotConsume(t *testing.T) {
	l := New(1, 0.01)
	for i := 0; i < 5; i++ {
		if ok, _ := l.Peek("a"); !ok {
			t.Fatal("Peek tidak boleh mengambil token")
		}
	}
	l.Spend("a")
	if ok, _ := l.Peek("a"); ok {
		t.Fatal("setelah Spend harus habis")
	}
	l.Spend("a") // tidak panik dan tidak negatif
}

func TestKnownTTLAndCap(t *testing.T) {
	now := time.Unix(1000, 0)
	k := NewKnown(time.Hour, 2)
	k.now = func() time.Time { return now }
	k.Add("a")
	now = now.Add(time.Minute)
	k.Add("b")
	now = now.Add(time.Minute)
	k.Add("c") // penuh: yang tertua (a) dibuang
	if k.Has("a") || !k.Has("b") || !k.Has("c") {
		t.Fatal("entri tertua harus dibuang")
	}
	now = now.Add(2 * time.Hour)
	if k.Has("b") {
		t.Fatal("entri kedaluwarsa harus hilang")
	}
}

func TestLoginGuardKnownIPExempt(t *testing.T) {
	g := NewLoginGuard()
	g.Success("t|budi", "1.1.1.1")
	for i := 0; i < 25; i++ {
		g.Fail("t|budi") // penyerang dari IP lain
	}
	if blocked, wait := g.Blocked("t|budi", "9.9.9.9"); !blocked || wait <= 0 {
		t.Fatalf("IP asing harus diblokir dengan waktu tunggu, blocked=%v wait=%v", blocked, wait)
	}
	if blocked, _ := g.Blocked("t|budi", "1.1.1.1"); blocked {
		t.Fatal("IP yang pernah berhasil tidak boleh diblokir")
	}
	if blocked, _ := g.Blocked("t|sari", "9.9.9.9"); blocked {
		t.Fatal("akun lain tidak terdampak")
	}
}
