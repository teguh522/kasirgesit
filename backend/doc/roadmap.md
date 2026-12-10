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

## Tahap 4 — Sinkron transaksi (Direncanakan)
- Tabel `sales`, `sale_items`, `payments`, `stock_movements`.
- `POST /api/sync/transactions` idempoten (UUID client), pengurangan stok dalam satu DB transaction.
- Worker outbox di klien, percobaan ulang, indikator jumlah belum terkirim.
- Tes otomatis `go test` untuk idempotensi dan stok.

## Tahap 5 — Shift dan laporan (Direncanakan)
- Buka/tutup shift (modal awal, rekap sistem vs uang fisik, selisih).
- Barang masuk sederhana (menambah stok).
- Laporan harian: omzet, jumlah transaksi, produk terlaris, laba kotor, rekap per kasir.
- Impor produk dari Excel/CSV.

## Tahap 6 — Rilis (Direncanakan)
- Docker Compose produksi (app + Postgres), satu binary Go yang menyajikan frontend (`embed`).
- HTTPS, backup database, `CORS_ORIGINS` produksi.

## Ditunda (setelah MVP)
Supplier/PO, stok opname, member/poin, retur/void, promo, multi-cabang (kolom `store_id` sudah siap), printer ESC/POS langsung, pengelolaan kategori sebagai tabel, ganti sandi mandiri, log aktivitas.
