package config

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// LoadDotEnv memuat file KEY=nilai ke environment proses.
//
// Aturan (lihat backend/doc/dev-workflow.md):
//   - File tidak ada: dilewati (loaded=false, tanpa error).
//   - Variabel yang sudah ada di environment TIDAK ditimpa.
//   - Baris kosong dan baris berawalan # diabaikan; awalan "export " boleh.
//   - Nilai boleh diapit "..." atau '...'. Komentar di akhir baris tidak didukung.
//   - Format salah: error yang menyebut nomor barisnya (isi nilai tidak pernah ikut dicetak).
func LoadDotEnv(path string) (loaded bool, err error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("gagal membuka %s: %w", path, err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimSpace(sc.Text())
		if n == 1 {
			line = strings.TrimPrefix(line, "\ufeff") // BOM dari editor Windows
		}
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "export "))

		key, val, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" || strings.ContainsAny(key, " \t") {
			return false, fmt.Errorf("%s baris %d: format harus KEY=nilai", path, n)
		}
		val = unquote(strings.TrimSpace(val))

		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, val); err != nil {
				return false, fmt.Errorf("%s baris %d: %w", path, n, err)
			}
		}
	}
	if err := sc.Err(); err != nil {
		return false, fmt.Errorf("gagal membaca %s: %w", path, err)
	}
	return true, nil
}

func unquote(v string) string {
	if len(v) >= 2 {
		if q := v[0]; (q == '"' || q == '\'') && v[len(v)-1] == q {
			return v[1 : len(v)-1]
		}
	}
	return v
}
