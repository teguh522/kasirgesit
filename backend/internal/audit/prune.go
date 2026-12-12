package audit

import (
	"context"
	"time"

	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// pruneBatch: jumlah baris per perintah DELETE agar tabel tidak terkunci lama.
const pruneBatch = 5000

// Prune menghapus catatan yang lebih tua dari days hari (days <= 0: tidak melakukan apa pun) dan
// mengembalikan jumlah yang dihapus. Satu-satunya jalur penghapusan log; tidak dipicu pengguna.
func Prune(db *gorm.DB, days int, now time.Time) (int64, error) {
	if days <= 0 {
		return 0, nil
	}
	cutoff := now.AddDate(0, 0, -days)
	var total int64
	for {
		res := db.Exec("DELETE FROM activity_logs WHERE id IN (SELECT id FROM activity_logs WHERE created_at < ? ORDER BY id LIMIT ?)", cutoff, pruneBatch)
		if res.Error != nil {
			return total, res.Error
		}
		total += res.RowsAffected
		if res.RowsAffected < pruneBatch {
			return total, nil
		}
	}
}

// StartPruner menjalankan Prune saat start lalu tiap 24 jam sampai ctx selesai.
func StartPruner(ctx context.Context, db *gorm.DB, days int) {
	if days <= 0 {
		log.Info("pemangkasan log aktivitas nonaktif (ACTIVITY_RETENTION_DAYS=0)")
		return
	}
	run := func() {
		n, err := Prune(db, days, time.Now())
		switch {
		case err != nil:
			log.Errorf("pemangkasan log aktivitas gagal setelah %d baris: %v", n, err)
		case n > 0:
			log.Infof("pemangkasan log aktivitas: %d catatan lebih tua dari %d hari dihapus", n, days)
		}
	}
	go func() {
		run()
		t := time.NewTicker(24 * time.Hour)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				run()
			}
		}
	}()
}
