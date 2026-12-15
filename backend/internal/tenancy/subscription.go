package tenancy

import (
	"time"

	"kasirgesit/internal/models"
)

// Aturan masa aktif langganan (tahap 24). Tanggal berakhir inklusif, zona Asia/Jakarta.
const (
	WarnDays  = 7 // banner kuning mulai H-7
	GraceDays = 3 // masa tenggang setelah berakhir

	SubNone     = "none"     // tanpa batas
	SubActive   = "active"   // lebih dari WarnDays hari
	SubExpiring = "expiring" // 0..WarnDays hari lagi
	SubGrace    = "grace"    // sudah lewat, masih dalam masa tenggang
	SubExpired  = "expired"  // lewat masa tenggang: diblokir

	DateLayout = "2006-01-02"
)

var jakarta = func() *time.Location {
	if l, err := time.LoadLocation("Asia/Jakarta"); err == nil {
		return l
	}
	return time.FixedZone("WIB", 7*3600)
}()

// SubscriptionState menghitung status dan sisa hari dari tanggal berakhir (YYYY-MM-DD) pada waktu now.
// daysLeft nil bila tanpa batas atau tanggal tidak terbaca.
func SubscriptionState(end string, now time.Time) (string, *int) {
	if end == "" {
		return SubNone, nil
	}
	e, err := time.ParseInLocation(DateLayout, end, jakarta)
	if err != nil {
		return SubNone, nil
	}
	n := now.In(jakarta)
	today := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, jakarta)
	d := int(e.Sub(today).Hours()/24 + 0.5)
	if e.Before(today) {
		d = -int((today.Sub(e).Hours() + 12) / 24)
	}
	state := SubActive
	switch {
	case d < -GraceDays:
		state = SubExpired
	case d < 0:
		state = SubGrace
	case d <= WarnDays:
		state = SubExpiring
	}
	return state, &d
}

// SubscriptionBlocked = true bila langganan lewat masa tenggang.
func SubscriptionBlocked(t *models.Tenant, now time.Time) bool {
	s, _ := SubscriptionState(t.SubscriptionEnd, now)
	return s == SubExpired
}

// ValidDate memeriksa format YYYY-MM-DD yang sah.
func ValidDate(s string) bool {
	_, err := time.Parse(DateLayout, s)
	return err == nil
}

// ExpiredMessage = pesan penolakan untuk langganan habis.
const ExpiredMessage = "Masa langganan usaha Anda sudah habis. Hubungi Kasirgesit untuk perpanjangan."
