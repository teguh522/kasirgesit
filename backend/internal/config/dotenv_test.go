package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeEnv(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadDotEnv_Parse(t *testing.T) {
	for _, k := range []string{"T_PLAIN", "T_DSN", "T_QUOTED", "T_SINGLE", "T_EXPORT", "T_HASH", "T_EMPTY", "T_SPACED"} {
		t.Setenv(k, "") // daftarkan agar dipulihkan setelah tes
		os.Unsetenv(k)
	}
	p := writeEnv(t, "\ufeff# komentar\n\nT_PLAIN=abc\nT_DSN=host=localhost user=x password=y port=5433\n"+
		"T_QUOTED=\"nilai berspasi\"\nT_SINGLE='kutip tunggal'\nexport T_EXPORT=ya\nT_HASH=pass#word\nT_EMPTY=\n  T_SPACED = dipangkas  \n")

	loaded, err := LoadDotEnv(p)
	if err != nil || !loaded {
		t.Fatalf("loaded=%v err=%v", loaded, err)
	}
	want := map[string]string{
		"T_PLAIN":  "abc",
		"T_DSN":    "host=localhost user=x password=y port=5433", // '=' dan spasi di dalam nilai aman
		"T_QUOTED": "nilai berspasi",
		"T_SINGLE": "kutip tunggal",
		"T_EXPORT": "ya",
		"T_HASH":   "pass#word", // # di tengah nilai bukan komentar
		"T_EMPTY":  "",
		"T_SPACED": "dipangkas",
	}
	for k, v := range want {
		got, ok := os.LookupEnv(k)
		if !ok || got != v {
			t.Errorf("%s = %q (ada=%v), want %q", k, got, ok, v)
		}
	}
}

func TestLoadDotEnv_EnvironmentWins(t *testing.T) {
	t.Setenv("T_WIN", "dari-environment")
	p := writeEnv(t, "T_WIN=dari-file\n")
	if _, err := LoadDotEnv(p); err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv("T_WIN"); got != "dari-environment" {
		t.Fatalf("environment harus menang, got %q", got)
	}
}

func TestLoadDotEnv_MissingFileIsFine(t *testing.T) {
	loaded, err := LoadDotEnv(filepath.Join(t.TempDir(), "tidak-ada.env"))
	if err != nil || loaded {
		t.Fatalf("loaded=%v err=%v, want false,nil", loaded, err)
	}
}

func TestLoadDotEnv_BadLineReportsLineNumberNotValue(t *testing.T) {
	p := writeEnv(t, "OK_KEY=1\nrahasia-tanpa-sama-dengan\n")
	_, err := LoadDotEnv(p)
	if err == nil || !strings.Contains(err.Error(), "baris 2") {
		t.Fatalf("want error menyebut baris 2, got %v", err)
	}
	if strings.Contains(err.Error(), "rahasia-tanpa-sama-dengan") {
		t.Fatalf("pesan error tidak boleh memuat isi baris: %v", err)
	}
	os.Unsetenv("OK_KEY")
}

func TestLoadDotEnv_FeedsConfigLoad(t *testing.T) {
	for _, k := range []string{"JWT_SECRET", "PORT"} {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}
	p := writeEnv(t, "JWT_SECRET=0123456789abcdef0123456789abcdef0123\nPORT=9099\n")
	if _, err := LoadDotEnv(p); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "9099" || len(cfg.JWTSecret) < 32 {
		t.Fatalf("config tidak terbaca dari .env: %+v", cfg)
	}
}
