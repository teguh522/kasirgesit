# Roadmap

Fokus: MVP yang cepat dipakai kasir Hasna Mart. Status: `Selesai`, `Berjalan`, `Direncanakan`.

## Tahap 1 — Backend dasar (Selesai)
- Server `net/http`, GORM, PostgreSQL, AutoMigrate, seed toko + admin.
- Auth JWT + bcrypt, batas percobaan login, peran admin/cashier.
- CRUD produk (soft delete, `since` untuk sinkron), pengguna, profil toko.
- Diuji dengan curl: auth, peran, duplikat, pemakaian ulang barcode, penguncian login, CORS.

## Tahap 2 — Frontend dasar (Selesai)
- Vite + React + TS, shadcn, token design system Kasirgesit, tema terang/gelap.
- PWA (precache, manifest, ikon), layout responsif (samping/bar bawah).
- Login (online dan offline), halaman Produk (cari, filter, tambah/ubah/hapus untuk admin).
- Dexie + pull produk + profil toko, badge Online/Offline, tombol sinkron.
- Diuji di Chrome: 24 skenario termasuk offline, kasir read-only, HP, tema gelap.

## Tahap 3 — Layar kasir (Selesai)
Rancangan: [frontend.md](frontend.md), [offline-sync.md](offline-sync.md). Diuji: 15 tes unit + 53 skenario Chrome (scan, diskon, tunai/QRIS, struk, tahan/lanjutkan, stok pending setelah pull, offline, HP/tablet, tema gelap, peran kasir).
- Katalog produk (kartu), cari/scan barcode (F2), filter kategori.
- Keranjang: ubah qty, hapus, diskon per transaksi; ≥1024px panel kanan 360px, <1024px bottom sheet.
- Tahan pesanan (F4) dan lanjutkan.
- Bayar (F9): tunai dengan kembalian, QRIS/transfer (ditandai lunas oleh kasir).
- Struk: `window.print()` dengan layout thermal 58/80mm; nama toko, alamat, catatan kaki dari profil toko.
- Transaksi ditulis ke IndexedDB (outbox) + stok lokal berkurang. Belum dikirim ke server.
- Pengaturan toko (nama, alamat, catatan kaki): endpoint `PUT /api/store`; lebar kertas struk per perangkat.
- Badge "N belum terkirim" di header (pengiriman sendiri di tahap 4).
- Aturan stok lokal: stok server dikurangi transaksi pending (`applyPendingStock`).
- Tes unit untuk logika uang (keranjang, kembalian, nomor struk, stok pending).

## Tahap 4 — Sinkron transaksi (Selesai)
- Tabel `sales`, `sale_items`, `payments`, `stock_movements`.
- `POST /api/sync/transactions` idempoten (UUID client), pengurangan stok dalam satu DB transaction.
- Worker outbox di klien, percobaan ulang, indikator jumlah belum terkirim.
- Tes otomatis `go test` (butuh `TEST_DB_DSN`) untuk idempotensi, validasi, dan stok.
- Status `failed` dan kartu Sinkronisasi di Pengaturan; badge "N gagal dikirim".

## Tahap 5 — Shift dan laporan harian (Selesai)
- Buka/tutup shift di perangkat (modal awal, rekap sistem vs uang fisik, selisih), bekerja offline, dikirim lewat `POST /api/sync/shifts`.
- Penjualan wajib berada dalam shift terbuka; `sales.shift_id` terisi.
- Laporan harian (admin, online): omzet, jumlah transaksi, laba kotor, diskon, per metode bayar, per kasir, produk terlaris, daftar shift beserta selisih kas.

## Tahap 5b — Stok masuk dan impor (Selesai)
Dipisah dari tahap 5 agar shift dan laporan bisa dipakai lebih dulu. Keduanya khusus admin dan **hanya online** (sama dengan pengelolaan produk lain).
- Barang masuk: `POST /api/products/{id}/restock` menambah stok (opsional memperbarui harga beli), tercatat di kartu stok (`reason = restock`).
- Impor produk dari **CSV** (`POST /api/products/import`): tambah produk baru dan perbarui yang barcodenya sudah ada. Semua atau tidak sama sekali. File Excel (.xlsx) belum didukung: simpan sebagai CSV dari Excel.

## Tahap 5c — Riwayat dan cetak ulang struk (Selesai)
Permintaan tambahan setelah tahap 5b (kebutuhan pelanggan yang meminta struk lagi).
- Panel Riwayat di layar Kasir (transaksi perangkat ini, cari nomor struk, hari ini/semua) dan tombol **Cetak ulang** yang menandai salinan dengan "*** CETAK ULANG ***".
- Hanya frontend; tidak ada perubahan API atau skema.

## Tahap 5d — Laporan per rentang tanggal, cetak/PDF dan Excel (Selesai)
Permintaan tambahan: pengguna butuh laporan tercetak per rentang tanggal.
- `GET /api/reports/daily` menerima `from`/`to` (maks 366 hari) dengan rincian per hari; halaman Laporan mendapat pemilih rentang, **Cetak / simpan PDF** dan **Unduh Excel** (CSV). Detail: [api.md](api.md), [frontend.md](frontend.md).

## Tahap 5e — Laporan stok (Selesai)
Permintaan tambahan: laporan stok untuk admin. `GET /api/reports/stock` dan tab Stok di halaman Laporan (cetak/PDF dan Excel). Detail: [api.md](api.md), [frontend.md](frontend.md).

## Tahap 6 — Rilis (Selesai)
Rincian: [deployment.md](deployment.md).
- Satu binary Go yang menyajikan frontend (`go:embed`, paket `internal/web`), cache dan header keamanan yang benar untuk PWA.
- `Dockerfile` bertahap dan `docker-compose.prod.yml` (app + Postgres) dan `deploy/nginx.conf` (blok HTTP; HTTPS ditulis certbot; nginx dikelola di luar Docker).
- `GET /api/health` memeriksa database; `TRUSTED_PROXY` agar pembatas login memakai IP klien asli di belakang proxy.
- Skrip backup `pg_dump` dengan retensi, panduan pemulihan, dan `CORS_ORIGINS` produksi.

## Sebelum dipakai di toko (belum terverifikasi)
Bukan fitur baru; semuanya belum pernah dicoba di lingkungan nyata. Centang di sini setelah dicoba dan catat hasilnya.
- [ ] **Pemindai barcode USB**: scan di layar Kasir dan Produk, termasuk barcode yang tidak ditemukan.
- [ ] **Printer thermal 58/80 mm**: cetak struk dan cetak ulang dari `window.print()`; cek lebar kertas, pemotongan, dan margin ([frontend.md](frontend.md)).
- [ ] **Pemasangan PWA di HP kasir**: tambah ke layar utama, buka tanpa internet, transaksi offline lalu sinkron.
- [ ] **HTTPS dengan certbot** di server nyata ([deployment.md](deployment.md#langkah-pertama-server-baru)); nginx dan `TRUSTED_PROXY` benar.
- [ ] **Backup terjadwal (cron)** berjalan dan satu kali **pemulihan** dicoba ([deployment.md](deployment.md#backup-dan-pemulihan)).
- [ ] **Rilis ulang yang mengubah skema** pada database berisi data (AutoMigrate tidak merusak data) ([deployment.md](deployment.md#memperbarui-rilis-baru)).
- [ ] **Pelatihan kasir**: satu shift terbuka per perangkat; transaksi baru masuk laporan setelah terkirim (online); status "belum terkirim" dan "gagal dikirim".

## Ditunda (setelah MVP)
Urutan menurut manfaat untuk toko dan seberapa mungkin dibutuhkan; belum dijadwalkan. Bila dikerjakan, dokumen terkait diperbarui lebih dulu (aturan di [CLAUDE.md](../../CLAUDE.md)).

| Prioritas | Fitur | Alasan dan dampak |
| --- | --- | --- |
| Tinggi | **Retur / void transaksi** | Salah input dan barang kembali pasti terjadi; kini tidak ada cara membatalkan transaksi. Memengaruhi laporan (omzet, laba), stok (`stock_movements`), dan sinkron offline (status `void` harus idempoten). Kolom `sales.status` sudah ada. |
| Tinggi | **Stok opname** | Mencocokkan stok fisik dengan sistem; kini stok hanya bisa ditambah lewat barang masuk. Akan memakai `stock_movements.reason = adjustment` (sudah tercantum di [data-model.md](data-model.md)). |
| Tinggi | **Ganti sandi mandiri dan kelola kasir** | Sandi/PIN belum bisa diubah pengguna; kasir baru belum bisa dikelola dari aplikasi. Lihat "Yang belum ada" di [security.md](security.md#yang-belum-ada-catat-sebelum-dibangun). |
| Sedang | **Log aktivitas** | Menutup risiko yang diterima di [security.md](security.md): cetak ulang struk, impor produk, transaksi dengan harga yang dipilih sendiri, dan void/ubah harga tidak berjejak. |
| Sedang | **Supplier dan PO** | Barang masuk kini tanpa data pemasok. |
| Sedang | **Pengelolaan kategori sebagai tabel** | Kategori masih teks bebas di produk, rawan salah ketik. |
| Rendah | **Promo, member/poin** | Tambahan untuk pelanggan; belum mendesak. |
| Rendah | **Printer ESC/POS langsung** | `window.print()` cukup untuk MVP. |
| Nanti | **Multi-cabang** | Kolom `store_id` sudah ada di semua tabel; tunggu toko kedua. |

Catatan: pencabutan token/sesi dari server juga belum ada (security.md); dipertimbangkan bersama log aktivitas dan ganti sandi.
