# Dokumentasi Sistem Kasirgesit

Kasirgesit (kasirgesit.com) adalah aplikasi POS web yang tetap bisa dipakai saat internet mati. Toko pertama: Hasna Mart. Arah produk: SaaS multi-tenant (banyak usaha, tiap usaha banyak toko, modul diatur per jenis usaha), tahap 7.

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
| [deployment.md](deployment.md) | Produksi: Docker Compose, HTTPS, satu binary, backup, rilis | cara rilis/produksi berubah |
| [dev-workflow.md](dev-workflow.md) | Cara kerja tim, alur dokumentasi-dulu, cara menjalankan, pengujian | proses kerja berubah |
| [roadmap.md](roadmap.md) | Tahap pengerjaan dan statusnya | status tahap berubah |
| [changelog.md](changelog.md) | Riwayat perubahan per tanggal | **setiap** perubahan |

## Status singkat (per 2026-12-10)

| Tahap | Isi | Status |
| --- | --- | --- |
| 1 | Backend: auth, produk, pengguna, toko | Selesai |
| 2 | Frontend: PWA, design system, login, produk, pull sinkron | Selesai |
| 3 | Layar kasir, bayar, struk (transaksi lokal) | Selesai |
| 4 | Outbox: kirim transaksi ke server, pengurangan stok | Selesai |
| 5 | Shift kasir, laporan harian | Selesai |
| 5b | Barang masuk, impor produk CSV | Selesai |
| 5c | Riwayat transaksi dan cetak ulang struk | Selesai |
| 5d | Laporan per rentang tanggal, cetak/PDF dan Excel | Selesai |
| 5e | Laporan stok | Selesai |
| 6 | Docker Compose produksi, satu binary, HTTPS, backup | Selesai |
| 7 | SaaS multi-tenant (tenant, banyak toko, peran owner), modul per jenis usaha, konsol platform | Selesai (7a sampai 7e) |
| 8 | Supplier dan PO (modul `purchasing`) | Selesai |
| 10 | Stok opname (modul `inventory.opname`) | Selesai |
| 11 | Retur penjualan (modul `sales.returns`) | Selesai |
| 12 | Ganti sandi mandiri | Selesai |
| 13 | Keranjang tahan mati lampu | Selesai |
| 14 | Kategori rapi | Selesai |
| 15 | Log aktivitas | Selesai |
| 16 | Pencabutan sesi | Selesai |
| 17 | Log cetak ulang struk dan login | Selesai |
| 18 | Pemangkasan dan ekspor log aktivitas | Selesai |
| 19 | Pembatas laju dan pengerasan produksi | Selesai |
| 20 | Integritas harga, token ber-exp, log sistem (logrus) | Selesai |
| 21 | Retur ke supplier | Selesai |
| 22 | Barang rusak/kedaluwarsa (pemusnahan) | Selesai |
| 23 | Pengguna aktif dan reset sandi di konsol platform | Selesai |
| 24 | Masa aktif langganan (bulanan/tahunan, banner H-7) | Selesai |

## Istilah

- **Offline-first**: kasir bekerja ke database lokal di browser; server dihubungi lewat sinkronisasi.
- **Outbox**: antrean transaksi lokal yang menunggu dikirim ke server.
- **Pull**: mengambil perubahan data master (produk) dari server ke perangkat.
- **Push**: mengirim transaksi dari perangkat ke server.
- **Soft delete**: data hanya ditandai terhapus (`deleted_at`), tidak dibuang dari database.
