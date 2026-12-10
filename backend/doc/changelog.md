# Changelog

Catat **setiap** perubahan di sini, terbaru di atas. Entri dibuat berstatus `Direncanakan` sebelum kode ditulis, lalu diubah menjadi `Selesai` (lihat [dev-workflow.md](dev-workflow.md)). Template entri ada di akhir dokumen itu.

### 2026-12-10 — Layar kasir tahap 3 (Selesai)
- Layar Kasir (katalog, scan barcode, keranjang, diskon, tahan pesanan, bayar tunai/QRIS/transfer, struk cetak), halaman Pengaturan, `PUT /api/store`, badge "N belum terkirim".
- Transaksi disimpan lokal di IndexedDB (Dexie **v2**: `sales`, `heldOrders`); belum dikirim ke server (tahap 4). Stok tampil = stok server − transaksi pending.
- Dokumen diubah: api.md, data-model.md, offline-sync.md, frontend.md, roadmap.md, README.md.
- Dampak ke tim: skema Dexie naik ke v2 (otomatis saat aplikasi dibuka); backend menambah route `PUT /api/store`; dependensi dev baru `vitest` (`npm test`).
- Penyesuaian dari rencana: `payments[].amount` = total transaksi (bukan uang diterima); saran uang diterima memakai pembulatan 10rb/50rb/100rb; `ConfirmDialog` dan `RupiahInput` dijadikan komponen bersama; daftar pesanan tertahan memakai `Sheet` dari kanan.
- Diuji: 15 tes unit (vitest) dan 53 skenario di Chrome termasuk offline. Struk diuji sampai pemanggilan `window.print()` dan isi struk; **tampilan cetak di printer thermal asli belum diuji** (perlu dicoba di perangkat toko).

### 2026-12-10 — Dokumentasi sistem dan CLAUDE.md (Selesai)
- Menambah `CLAUDE.md` di root dan folder `backend/doc/` (arsitektur, API, model data, offline-sync, frontend, keamanan, alur kerja, roadmap). Menetapkan aturan dokumentasi dulu, baru kode.
- Dokumen diubah: seluruh isi `backend/doc/`.
- Dampak ke tim: setiap fitur baru wajib memperbarui dokumen terkait dan changelog sebelum kode.

### 2026-12-10 — Frontend PWA tahap 2 (Selesai)
- Vite + React + TS + shadcn + Tailwind v4, token design system Kasirgesit (terang/gelap), PWA offline, layout responsif.
- Login online dan offline (hash PBKDF2 lokal), halaman Produk, pull sinkron produk dan profil toko ke IndexedDB (Dexie v1).
- Dokumen diubah: frontend.md, offline-sync.md, security.md, architecture.md.
- Dampak ke tim: `npm install` di `frontend/`; setelah `shadcn add`, perbaiki impor `cn`. Bundle JS 523 KB. `npm audit` melaporkan 1 temuan sedang di tool build (`glob` via `workbox-build`), tidak ikut ke pengguna.

### 2026-12-10 — Endpoint profil toko (Selesai)
- `GET /api/store` (admin, cashier) agar nama toko tidak ditanam di frontend.
- Dokumen diubah: api.md.

### 2026-12-10 — Backend tahap 1 (Selesai)
- Server `net/http` + GORM + PostgreSQL, seed toko dan admin, auth JWT, CRUD produk dan pengguna, `since` untuk sinkron produk.
- Perbaikan saat uji: barcode kembar kini `409` (bukan 500) lewat `TranslateError: true`; barcode produk yang dihapus bisa dipakai lagi (partial unique index `WHERE deleted_at IS NULL`).
- Dokumen diubah: api.md, data-model.md, security.md, architecture.md.
- Dampak ke tim: butuh `JWT_SECRET` ≥ 32 karakter dan `ADMIN_PASSWORD` ≥ 8 karakter saat pertama jalan. Bila database dev dibuat sebelum perbaikan index, hapus tabel `products` agar index baru terbentuk (`AutoMigrate` tidak mengganti index lama).
