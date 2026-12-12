// Package applog menyiapkan log sistem dengan logrus (tahap 20, lihat doc/security.md):
// konsol menerima semua tingkat Info ke atas; berkas (dirotasi) hanya Warn, Error, Fatal, Panic dalam JSON.
// Jangan mencatat sandi, PIN, token, atau isi body.
package applog

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

// Off menonaktifkan berkas log (hanya konsol).
const Off = "off"

// fileHook menulis peristiwa bertingkat Warn ke atas ke w sebagai JSON.
type fileHook struct {
	w io.Writer
	f logrus.Formatter
}

func (h *fileHook) Levels() []logrus.Level {
	return []logrus.Level{logrus.WarnLevel, logrus.ErrorLevel, logrus.FatalLevel, logrus.PanicLevel}
}

func (h *fileHook) Fire(e *logrus.Entry) error {
	b, err := h.f.Format(e)
	if err != nil {
		return err
	}
	_, err = h.w.Write(b)
	return err
}

// Setup mengatur logger standar logrus. path kosong atau Off = tanpa berkas.
// Mengembalikan fungsi penutup berkas (aman dipanggil kapan saja).
func Setup(path string) (func(), error) {
	logrus.SetOutput(os.Stdout)
	logrus.SetLevel(logrus.InfoLevel)
	logrus.SetFormatter(&logrus.TextFormatter{FullTimestamp: true, TimestampFormat: "2006-01-02 15:04:05"})
	if path == "" || strings.EqualFold(path, Off) {
		return func() {}, nil
	}
	// Pastikan berkas bisa ditulis sekarang, bukan baru saat galat pertama terjadi.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		if os.IsNotExist(err) {
			if mkErr := os.MkdirAll(dir(path), 0o750); mkErr == nil {
				f, err = os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
			}
		}
		if err != nil {
			return nil, fmt.Errorf("LOG_FILE %q tidak bisa ditulis: %w. Periksa izin folder atau isi LOG_FILE=off", path, err)
		}
	}
	_ = f.Close()
	lj := &lumberjack.Logger{Filename: path, MaxSize: 20, MaxBackups: 5, MaxAge: 30, Compress: true}
	logrus.AddHook(&fileHook{w: lj, f: &logrus.JSONFormatter{TimestampFormat: "2006-01-02T15:04:05.000Z07:00"}})
	return func() { _ = lj.Close() }, nil
}

func dir(p string) string {
	if i := strings.LastIndexAny(p, `/\`); i > 0 {
		return p[:i]
	}
	return "."
}

// GormWriter menjadi tujuan logger GORM: query lambat = Warn, selebihnya (galat) = Error.
type GormWriter struct{}

func (GormWriter) Printf(format string, args ...any) {
	msg := strings.TrimSpace(fmt.Sprintf(format, args...))
	if strings.Contains(msg, "SLOW SQL") {
		logrus.Warn("gorm: " + msg)
		return
	}
	logrus.Error("gorm: " + msg)
}
