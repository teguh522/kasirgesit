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
