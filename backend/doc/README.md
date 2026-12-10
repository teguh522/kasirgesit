# Dokumentasi Sistem Kasirgesit

Kasirgesit (kasirgesit.com) adalah aplikasi POS web yang tetap bisa dipakai saat internet mati. Toko pertama: Hasna Mart.

Folder ini adalah **sumber kebenaran** untuk seluruh tim. Aturannya: **dokumentasi diperbarui dulu, baru kode** (lihat [CLAUDE.md](../../CLAUDE.md) dan [dev-workflow.md](dev-workflow.md)).

## Daftar dokumen

| Dokumen | Isi | Perbarui bila |
| --- | --- | --- |
| [architecture.md](architecture.md) | Gambaran besar, stack, alur data, struktur proyek | stack atau alur berubah |
| [api.md](api.md) | Seluruh endpoint HTTP, format request/response, error | endpoint ditambah/diubah |
| [data-model.md](data-model.md) | Tabel PostgreSQL dan aturan datanya | tabel/field berubah |
| [offline-sync.md](offline-sync.md) | Data lokal di browser (Dexie), aturan sinkron, login offline | skema lokal atau sinkron berubah |
| [frontend.md](frontend.md) | Layar, komponen, design system, responsif, pintasan | UI atau pola komponen berubah |
| [security.md](security.md) | Auth, peran, batasan akses, keputusan keamanan | auth/peran/keamanan berubah |
| [dev-workflow.md](dev-workflow.md) | Cara kerja tim, alur dokumentasi-dulu, cara menjalankan, pengujian | proses kerja berubah |
| [roadmap.md](roadmap.md) | Tahap pengerjaan dan statusnya | status tahap berubah |
| [changelog.md](changelog.md) | Riwayat perubahan per tanggal | **setiap** perubahan |

## Status singkat (per 2026-12-10)

| Tahap | Isi | Status |
| --- | --- | --- |
| 1 | Backend: auth, produk, pengguna, toko | Selesai |
| 2 | Frontend: PWA, design system, login, produk, pull sinkron | Selesai |
| 3 | Layar kasir, bayar, struk (transaksi lokal) | Selesai |
| 4 | Outbox: kirim transaksi ke server, pengurangan stok | Direncanakan |
| 5 | Shift kasir, laporan harian | Direncanakan |
| 6 | Docker Compose produksi, satu binary | Direncanakan |

## Istilah

- **Offline-first**: kasir bekerja ke database lokal di browser; server dihubungi lewat sinkronisasi.
- **Outbox**: antrean transaksi lokal yang menunggu dikirim ke server.
- **Pull**: mengambil perubahan data master (produk) dari server ke perangkat.
- **Push**: mengirim transaksi dari perangkat ke server.
- **Soft delete**: data hanya ditandai terhapus (`deleted_at`), tidak dibuang dari database.
