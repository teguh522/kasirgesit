package config

import "testing"

func TestLoad_ActivityRetentionDays(t *testing.T) {
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")
	for val, want := range map[string]int{"": 183, "90": 90, "0": 0} {
		t.Setenv("ACTIVITY_RETENTION_DAYS", val)
		c, err := Load()
		if err != nil || c.ActivityRetentionDays != want {
			t.Errorf("%q: %v %v, want %d", val, c, err, want)
		}
	}
	for _, bad := range []string{"-1", "enam", "1.5"} {
		t.Setenv("ACTIVITY_RETENTION_DAYS", bad)
		if _, err := Load(); err == nil {
			t.Errorf("%q harus ditolak", bad)
		}
	}
}

func TestLoad_RateUser(t *testing.T) {
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("RATE_USER_BURST", "")
	t.Setenv("RATE_USER_PER_SEC", "")
	c, err := Load()
	if err != nil || c.RateUserBurst != 120 || c.RateUserPerSec != 20 {
		t.Fatalf("bawaan: %+v %v", c, err)
	}
	t.Setenv("RATE_USER_BURST", "0")
	t.Setenv("RATE_USER_PER_SEC", "2.5")
	if c, err := Load(); err != nil || c.RateUserBurst != 0 || c.RateUserPerSec != 2.5 {
		t.Fatalf("nilai sendiri: %+v %v", c, err)
	}
	for _, kv := range [][2]string{{"RATE_USER_BURST", "-1"}, {"RATE_USER_BURST", "x"}, {"RATE_USER_PER_SEC", "-2"}, {"RATE_USER_PER_SEC", "cepat"}} {
		t.Setenv("RATE_USER_BURST", "120")
		t.Setenv("RATE_USER_PER_SEC", "20")
		t.Setenv(kv[0], kv[1])
		if _, err := Load(); err == nil {
			t.Errorf("%s=%s harus ditolak", kv[0], kv[1])
		}
	}
}
