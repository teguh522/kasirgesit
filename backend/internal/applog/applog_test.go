package applog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sirupsen/logrus"
)

func TestSetup_FileGetsOnlyWarnAndAbove(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "app.log")
	closeFn, err := Setup(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { logrus.StandardLogger().ReplaceHooks(logrus.LevelHooks{}) })
	logrus.Info("hanya konsol")
	logrus.WithField("path", "/api/x").Warn("peringatan")
	logrus.Error("galat")
	closeFn()

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 2 {
		t.Fatalf("berkas harus berisi 2 baris (warn, error), dapat %d: %q", len(lines), b)
	}
	var e struct{ Level, Msg, Path string }
	if err := json.Unmarshal([]byte(lines[0]), &e); err != nil || e.Level != "warning" || e.Msg != "peringatan" || e.Path != "/api/x" {
		t.Fatalf("baris 1: %+v %v", e, err)
	}
	if strings.Contains(string(b), "hanya konsol") {
		t.Fatal("Info tidak boleh masuk berkas")
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Fatalf("izin berkas %v, want 0600", fi.Mode().Perm())
	}
}

func TestSetup_OffAndBadPath(t *testing.T) {
	if _, err := Setup(Off); err != nil {
		t.Fatal(err)
	}
	if _, err := Setup(""); err != nil {
		t.Fatal(err)
	}
	if _, err := Setup("/proc/tidak-bisa/app.log"); err == nil {
		t.Fatal("path tak bisa ditulis harus galat dengan pesan jelas")
	}
}

func TestGormWriterLevels(t *testing.T) {
	path := filepath.Join(t.TempDir(), "g.log")
	closeFn, _ := Setup(path)
	t.Cleanup(func() { logrus.StandardLogger().ReplaceHooks(logrus.LevelHooks{}) })
	GormWriter{}.Printf("SLOW SQL >= %s", "500ms")
	GormWriter{}.Printf("boom %d", 1)
	closeFn()
	b, _ := os.ReadFile(path)
	s := string(b)
	if !strings.Contains(s, `"level":"warning"`) || !strings.Contains(s, `"level":"error"`) || !strings.Contains(s, "gorm: boom 1") {
		t.Fatalf("tingkat gorm salah: %s", s)
	}
}
