package tenancy

import (
	"testing"
	"time"
)

func TestSubscriptionState(t *testing.T) {
	// 20 Des 2026 pukul 23:30 WIB = 16:30 UTC: tanggal Jakarta tetap 20 Des.
	now := time.Date(2026, 12, 20, 16, 30, 0, 0, time.UTC)
	cases := []struct {
		end   string
		state string
		days  int
	}{
		{"", SubNone, 0},
		{"2027-01-01", SubActive, 12},
		{"2026-12-28", SubActive, 8},
		{"2026-12-27", SubExpiring, 7},
		{"2026-12-21", SubExpiring, 1},
		{"2026-12-20", SubExpiring, 0},
		{"2026-12-19", SubGrace, -1},
		{"2026-12-17", SubGrace, -3},
		{"2026-12-16", SubExpired, -4},
		{"2025-12-20", SubExpired, -365},
		{"salah", SubNone, 0},
	}
	for _, c := range cases {
		s, d := SubscriptionState(c.end, now)
		if s != c.state {
			t.Errorf("%q: state %s, want %s", c.end, s, c.state)
		}
		if c.state != SubNone && (d == nil || *d != c.days) {
			t.Errorf("%q: days %v, want %d", c.end, d, c.days)
		}
		if c.state == SubNone && d != nil {
			t.Errorf("%q: days harus nil", c.end)
		}
	}
	// Lewat tengah malam Jakarta (17:30 UTC = 00:30 WIB 21 Des): hari terakhir 20 Des jadi grace.
	if s, _ := SubscriptionState("2026-12-20", time.Date(2026, 12, 20, 17, 30, 0, 0, time.UTC)); s != SubGrace {
		t.Errorf("setelah tengah malam WIB: %s, want grace", s)
	}
}
