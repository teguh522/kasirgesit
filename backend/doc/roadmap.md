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

## Tahap 7 — SaaS multi-tenant dan modul per jenis usaha (Selesai: 7a sampai 7e)
Kasirgesit melayani banyak tenant (usaha), tiap tenant punya beberapa toko, dan pemilik platform mengatur modul yang terbuka per tenant. Ruang lingkup: hanya jenis usaha **retail**; arsitektur modul disiapkan agar restoran bisa ditambah tanpa mengubah inti. Rancangan: [architecture.md](architecture.md#multi-tenant-dan-modul-tahap-7), [data-model.md](data-model.md#multi-tenant-tahap-7), [security.md](security.md#isolasi-tenant-tahap-7), [offline-sync.md](offline-sync.md#pemisahan-data-per-toko-tahap-7).

Keputusan: login dengan kode usaha; satu database bersama (`tenant_id` hanya di tabel tingkat tenant); pengguna boleh punya akses ke beberapa toko; cakupan = fondasi + konsol platform minimal (tanpa daftar mandiri dan penagihan).

- **7a Skema dan tenancy** (Selesai, 2026-12-10): model `Tenant`, `UserStore`, `TenantFeature`, `PlatformUser`; paket `internal/features`; paket `internal/tenancy` (buat tenant, daftar fitur, akses toko); `TenantGuard`; `RequireFeature`; tes isolasi antar tenant. **Ikut dikerjakan di 7a** karena tak bisa dipisah (kolom `users.store_id` dihapus dan guard butuh klaim `tid`): login dengan `tenant_code`, klaim token `tid`/`aud`, `GET /api/me` bentuk baru, peran `owner` di route, dan `/api/users` versi minimal per tenant (pengguna baru diberi akses ke toko aktif). Seed admin/toko dari env dihapus; `PLATFORM_ADMIN_*` membuat platform admin (tanpa konsol sampai 7e; pada database baru, tenant dev dibuat dengan `go run ./cmd/seed-tenant` sampai 7e selesai). Diuji: `go test -p 1 ./...` (tenancy, guard, fitur, isolasi dua tenant, login). Tanpa migrasi data lama: belum ada data produksi, database dibuat ulang. **Frontend belum kompatibel**: form login belum mengirim kode usaha, jadi aplikasi web tidak bisa masuk ke backend ini sampai 7c selesai; jangan rilis 7a tanpa 7c.
- **7b Auth dan pengelolaan** (Selesai, 2026-12-10; `switch-store` dikerjakan di 7c): `store_ids` pada `/api/users`, endpoint `/api/stores` (owner), batas `max_stores`/`max_users` ditegakkan dengan penguncian baris tenant, `PlatformAuth` dan login platform. Diuji di `tenant_test.go` (CRUD dan batas toko, akses toko dan batas pengguna, pemisahan token platform/tenant, pembatas login platform).
- **7c Frontend perangkat** (Selesai, 2026-12-10): database Dexie per toko, form login dengan kode usaha, pemilih toko (memakai `POST /api/auth/switch-store`, ditambahkan di sini), peran `owner` di UI, penegakan fitur di menu, rute, tab, dan tombol. Diuji: `npx tsc -b`, `npm test` (48 tes), build, dan 29 skenario di Chrome (login kode usaha, dua database toko terpisah, pindah toko dan peringatan data belum terkirim, fitur dimatikan di server, login offline per usaha, kasir satu toko, transaksi nyata terkirim) pada 1280, 820, dan 390px. **Aplikasi web kini bisa dipakai lagi.** Belum diuji: tema gelap untuk komponen baru.
- **7d Halaman owner** (Selesai): halaman Toko (`/toko`) dan Pengguna (`/pengguna`), dibuka dari kartu "Kelola usaha" di Pengaturan.
- **7e Konsol platform** (Selesai): API `/api/platform/*` dan UI `/platform` (daftar usaha, buat usaha, ubah nama/status/batas, sakelar modul).

Di luar tahap 7 (ditunda): pendaftaran tenant mandiri, paket/penagihan, katalog produk bersama antar toko, laporan gabungan lintas toko, Row-Level Security Postgres, modul restoran (meja, dapur), dan pencabutan sesi dari server.

## Tahap 8 — Supplier dan PO (Selesai)
Modul baru `purchasing` (per toko, hanya online). Rancangan: [api.md](api.md#supplier-dan-po-tahap-8-modul-purchasing), [data-model.md](data-model.md#supplier-dan-po-tahap-8-direncanakan), [frontend.md](frontend.md#pembelian-supplier-dan-po-tahap-8-direncanakan), [security.md](security.md#supplier-dan-po-tahap-8), [offline-sync.md](offline-sync.md#supplier-dan-po-tahap-8).

- **8a Backend** (Selesai): kunci fitur `purchasing` di katalog dan preset `retail`; model `Supplier`, `PurchaseOrder`, `PurchaseOrderItem`; handler supplier dan PO (buat, ubah draf, pesan, terima sebagian atau penuh, selesaikan, batalkan); penerimaan menambah stok, mengganti harga beli, dan menulis `stock_movements`. Tes: alur status, penerimaan bertahap, batas sisa, klik ganda (kunci baris), isolasi toko dan tenant, fitur mati (`403`).
- **8b Frontend** (Selesai): halaman `/pembelian` (tab Pesanan dan Supplier), form PO, detail dan aksi, dialog terima barang, cetak PO.
- Di luar tahap 8 (ditunda): hutang dan pembayaran ke supplier, retur ke supplier, harga per supplier/riwayat harga, PO offline, pengiriman PO lewat email/WhatsApp, riwayat penerimaan per PO sebagai daftar tersendiri (kini lewat kartu stok), dan kunci idempotensi.
- Catatan rilis: tenant yang **sudah ada** tidak otomatis mendapat modul ini; nyalakan `purchasing` di konsol platform.

## Tahap 10 — Stok opname (Selesai)
Modul baru `inventory.opname` (per toko, hanya online, admin/owner). Rancangan: [api.md](api.md#stok-opname-tahap-10-modul-inventoryopname), [data-model.md](data-model.md#stok-opname-tahap-10a-ada), [frontend.md](frontend.md#stok-opname-tahap-10-selesai), [security.md](security.md#stok-opname-tahap-10), [offline-sync.md](offline-sync.md#stok-opname-tahap-10).

Keputusan: bentuk **sesi opname** (dokumen berisi banyak produk, satu draf per toko, boleh sebagian); selisih dihitung dari **snapshot** stok saat produk dihitung dan diterapkan sebagai `stock + delta`; transaksi offline yang belum terkirim ditangani dengan peringatan di layar, bukan penguncian stok.

- **10a Backend** (Selesai, 2026-12-11): kunci fitur `inventory.opname` dan preset `retail`; model `StockOpname`, `StockOpnameItem`; handler (buat, simpan hitungan, hapus baris, selesaikan, batalkan); `stock_movements` `reason = adjustment`; `adjustment_qty` di laporan stok. Diuji: 9 tes Go (satu draf per toko, hitung ulang dan snapshot, selesai menyesuaikan stok dan kartu stok, penjualan setelah hitung tidak hilang, selisih 0 tanpa pergerakan, validasi, produk terhapus, isolasi tenant dan fitur mati, selesai dan buat serentak hanya sekali).
- **10b Frontend** (Selesai, 2026-12-11): halaman `/opname`, sheet hitung (scan/cari, simpan per baris, selisih berkata), peringatan outbox, cetak lembar hitung per kategori, kolom Penyesuaian di laporan stok (tabel, cetak, CSV). Diuji: `tsc`, 62 tes frontend (6 tes baru `opname.test.ts`), build, dan 38 pemeriksaan di Chrome terhadap backend nyata (scan dan fokus, hitung ulang, hapus, cetak, selesai lalu stok lokal ter-pull, laporan, batal, offline, 390px tanpa geser horizontal, tema gelap di 390 dan 820px).
- Di luar tahap 10 (ditunda): koreksi cepat per produk tanpa sesi, opname terjadwal/berulang, opname offline, persetujuan dua tahap, penguncian penjualan selama opname.
- Catatan rilis: tenant yang **sudah ada** tidak otomatis mendapat modul ini; nyalakan `inventory.opname` di konsol platform.

## Tahap 11 — Retur penjualan (Selesai)
Modul baru `sales.returns` (per toko, hanya online, admin/owner). Rancangan: [api.md](api.md#retur-penjualan-tahap-11-modul-salesreturns), [data-model.md](data-model.md#retur-penjualan-tahap-11-ada), [frontend.md](frontend.md#retur-penjualan-tahap-11-selesai), [security.md](security.md#retur-penjualan-tahap-11), [offline-sync.md](offline-sync.md#retur-penjualan-tahap-11).

Keputusan: **retur per barang** (sebagian, berkali-kali sampai habis; void penuh = retur semua barang); diproses **admin/owner, online**; uang kembali **mengikuti metode bayar asal** dan retur tunai dibebankan ke shift terbuka yang dipilih; barang dipilih per baris **masuk stok atau rusak**; struk asal tidak diubah; nilai dihitung server dengan diskon transaksi dibagi sebanding.

- **11a Backend** (Selesai, 2026-12-11): kunci fitur `sales.returns` dan preset `retail`; model `SaleReturn`, `SaleReturnItem`; handler struk (cari, detail), retur (buat idempoten, daftar, detail), shift terbuka; `stock_movements` `reason = return`; field retur di laporan harian dan `return_qty` di laporan stok. Diuji: 8 tes Go (rumus nilai kumulatif, retur sebagian lalu sisa dengan jumlah = total struk, stok hanya untuk barang masuk-stok, idempotensi, validasi, aturan shift tunai, laporan harian dan stok, 8 retur serentak tidak melebihi sisa, id sama serentak sekali, produk terhapus, isolasi tenant dan fitur mati).
- **11b Frontend** (Selesai, 2026-12-11): halaman `/retur`, form dua langkah, detail dan cetak bukti, retur di laporan harian (kartu, per hari, per metode, kolom Retur tunai di shift, cetak, Excel) dan laporan stok (kolom Retur). Diuji: `tsc`, 67 tes frontend (5 tes baru `returns.test.ts`), build, dan 29 pemeriksaan di Chrome terhadap backend nyata (retur sebagian lalu sisa, barang rusak, QRIS tanpa shift, stok lokal ter-pull, laporan, cetak bukti, offline, 390px tanpa geser horizontal, tema gelap).
- Di luar tahap 11 (ditunda): retur oleh kasir dan retur offline dari layar Kasir, persetujuan dua tahap, penukaran barang (tukar langsung), retur dengan metode pengembalian berbeda dari metode asal, pembagian refund untuk struk berbayar campuran, batas hari retur.
- Catatan rilis: tenant yang **sudah ada** tidak otomatis mendapat modul ini; nyalakan `sales.returns` di konsol platform.

## Tahap 12 — Ganti sandi mandiri (Selesai)
Semua peran bisa mengganti sandi/PIN sendiri dari Pengaturan (online, wajib sandi lama). Rancangan: [api.md](api.md#post-apiauthchange-password-tahap-12), [security.md](security.md#ganti-sandi-sendiri-tahap-12), [offline-sync.md](offline-sync.md#ganti-sandi-tahap-12), [frontend.md](frontend.md#ganti-sandi-tahap-12).

- **12a Backend** (Selesai, 2026-12-12): `POST /api/auth/change-password`, pembatas login dipakai bersama, tes.
- **12b Frontend** (Selesai, 2026-12-12): kartu "Ganti sandi" di Pengaturan, hash login offline diperbarui.
- Di luar tahap 12 (ditunda): pencabutan token/sesi lama setelah ganti sandi, "lupa sandi" mandiri (reset lewat email/WA).

## Tahap 13 — Keranjang tahan mati lampu (Selesai)
Keranjang kasir yang belum dibayar disimpan ke IndexedDB (`meta`, kunci `cart.active`) dan dipulihkan saat aplikasi dibuka lagi. Rancangan: [offline-sync.md](offline-sync.md#keranjang-aktif-tahap-13), [frontend.md](frontend.md). Tanpa perubahan backend, API, atau skema Dexie.

## Tahap 14 — Kategori rapi (Selesai)
Versi ringan dari "Pengelolaan kategori sebagai tabel": kategori tetap teks di produk, tetapi server merapikannya agar salah ketik dan beda huruf besar tidak memecah kategori. Rancangan: [api.md](api.md), [data-model.md](data-model.md). Pembersihan kategori lama dilakukan dengan mengubah produknya (form sudah menyarankan kategori yang ada). Tabel kategori, ganti nama massal, dan gabung kategori tetap ditunda.

## Tahap 15 — Log aktivitas (Selesai)
Server mencatat tindakan sensitif dan owner membacanya. Rancangan: [api.md](api.md#log-aktivitas-tahap-15), [data-model.md](data-model.md#log-aktivitas-tahap-15), [security.md](security.md#log-aktivitas-tahap-15), [frontend.md](frontend.md#log-aktivitas-tahap-15).

- **15a Backend** (Selesai, 2026-12-12): tabel `activity_logs`, paket `audit`, pemanggilan di handler, `GET /api/activity-logs`, tes.
- **15b Frontend** (Selesai, 2026-12-12): halaman `/aktivitas` (owner), tautan di Pengaturan.
- Di luar tahap 15 (ditunda; pemangkasan dan ekspor log dikerjakan di Tahap 18): (Log cetak ulang struk dan login dikerjakan di Tahap 17, pencabutan sesi di Tahap 16.)

## Tahap 16 — Pencabutan sesi (Selesai)
Server bisa mencabut token: ganti sandi, "keluar dari semua perangkat", dan perubahan sandi/peran/status/akses oleh owner. Rancangan: [api.md](api.md#pencabutan-sesi-tahap-16), [security.md](security.md#pencabutan-sesi-tahap-16), [data-model.md](data-model.md), [offline-sync.md](offline-sync.md#sesi-dicabut-tahap-16).

- **16a Backend** (Selesai, 2026-12-12): `users.token_version`, klaim `tv`, pemeriksaan di `TenantGuard` dan `switch-store`, `logout-all`, respons token baru pada ganti sandi, tes.
- **16b Frontend** (Selesai, 2026-12-12): simpan token baru setelah ganti sandi, tombol "Keluar dari semua perangkat lain", label log.
- Di luar tahap 16 (ditunda): mencabut sesi pengguna lain tanpa mengubahnya, pencabutan sesi offline, versi untuk token platform.

## Tahap 17 — Log cetak ulang struk dan login (Selesai)
Melengkapi Tahap 15. Rancangan: [api.md](api.md#post-apisyncactivity-tahap-17), [offline-sync.md](offline-sync.md#antrean-aktivitas-tahap-17), [security.md](security.md#log-aktivitas-tahap-15), [data-model.md](data-model.md#log-aktivitas-tahap-15).

- **17a Backend** (Selesai, 2026-12-12): `auth.login` dan `auth.login_locked` di server, kolom `activity_logs.client_id`, `POST /api/sync/activity`, tes.
- **17b Frontend** (Selesai, 2026-12-12): antrean `activityQueue` (Dexie v2), catat saat cetak ulang, kirim di `syncNow()`, label di halaman log.
- Di luar tahap 17 (ditunda): mencatat tiap kegagalan login, laporan "cetak ulang terbanyak".

## Tahap 18 — Pemangkasan dan ekspor log aktivitas (Selesai)
Keputusan pengguna: pemangkasan **otomatis**, masa simpan **6 bulan** (183 hari). Rancangan: [api.md](api.md#get-apiactivity-logsexport-tahap-18), [security.md](security.md#log-aktivitas-tahap-15), [data-model.md](data-model.md#log-aktivitas-tahap-15), [frontend.md](frontend.md#log-aktivitas-tahap-15).

- **18a Backend** (Selesai, 2026-12-12): `ACTIVITY_RETENTION_DAYS`, tugas harian `audit.Prune`, `GET /api/activity-logs/export` (CSV), `retention_days` pada daftar, tindakan `activity.export`, tes.
- **18b Frontend** (Selesai, 2026-12-12): keterangan masa simpan dan tombol "Unduh CSV" di halaman Log aktivitas.
- Di luar tahap 18 (ditunda): masa simpan berbeda per usaha, ekspor terjadwal otomatis, tombol hapus manual (sengaja tidak ada).

## Tahap 19 — Pembatas laju dan pengerasan produksi (Selesai)
Hasil tinjauan OWASP sebelum produksi. Rancangan: [security.md](security.md#pembatas-laju-tahap-19), [api.md](api.md), [deployment.md](deployment.md).

- **19a Backend** (Selesai, 2026-12-12): token bucket (`internal/ratelimit`), middleware per pengguna, bucket per akun di login (dengan IP dikenal), pembersihan berkala peta pembatas lama, logger GORM tanpa nilai parameter, env `RATE_USER_BURST`/`RATE_USER_PER_SEC`, tes.
- **19b nginx** (Selesai, 2026-12-12; sintaks lulus `nginx -t`, belum diuji di server nyata): `limit_req` per IP, `server_tokens off`, header proxy dipindah ke tingkat `server`.
- **19c Cloudflare** (Selesai, 2026-12-13; skrip diuji dengan sumber lokal palsu, belum dengan Cloudflare dan server nyata): `scripts/cloudflare-realip.sh` (IP asli dari `CF-Connecting-IP`), panduan firewall, SSL Full (strict), dan aturan cache di deployment.md; `limit_req_dry_run` tersedia sebagai komentar untuk pilot.
- Di luar tahap 19 (ditunda): kebijakan sandi lebih panjang (admin 12, PIN 6), pembatas terbagi untuk banyak instance (Redis).

## Tahap 20 — Integritas harga, token ber-exp, log sistem (Selesai)
Lanjutan tinjauan OWASP. Rancangan: [security.md](security.md#integritas-harga-dan-token-tahap-20), [api.md](api.md#harga-dari-server-tahap-20), [deployment.md](deployment.md).

- **20a Backend** (Selesai, 2026-12-12): `cost_price` dari server, `sale.price_below`, `WithExpirationRequired`, paket `applog` (logrus + file berotasi), semua `log.Printf` dialihkan ke logrus dengan tingkat benar, tes.
- **20b Frontend** (Selesai, 2026-12-12): label `sale.price_below` di halaman Log aktivitas.
- Di luar tahap 20 (ditunda): menolak harga di bawah harga produk (butuh kebijakan diskon), kirim log sistem ke layanan eksternal.

## Tahap 21 — Retur ke supplier (Selesai)
Barang dikembalikan dari toko ke supplier, memakai modul `purchasing`. Rancangan: [api.md](api.md#retur-ke-supplier-tahap-21-modul-purchasing), [data-model.md](data-model.md#retur-ke-supplier-tahap-21-direncanakan), [frontend.md](frontend.md#retur-ke-supplier-tahap-21-direncanakan), [security.md](security.md#retur-ke-supplier-tahap-21), [offline-sync.md](offline-sync.md#retur-ke-supplier-tahap-21).

Keputusan pengguna: dokumen **langsung selesai** (tanpa draf), **bebas per supplier** (tidak harus dari PO; nomor PO/faktur boleh dicatat), mencatat **jenis penyelesaian** (uang kembali, potong tagihan, tukar barang) dan **nilai** sebagai catatan saja (tanpa pelacakan utang); modul `purchasing` dipakai ulang sehingga tenant tidak perlu mengaktifkan modul baru.

- **21a Backend** (Selesai): model `SupplierReturn` dan `SupplierReturnItem`, `GET/POST /api/supplier-returns`, `GET /api/supplier-returns/{id}`, `stock_movements` `reason = supplier_return`, `supplier_return_qty` di laporan stok, tindakan log `supplier_return.create`, tes.
- **21b Frontend** (Selesai): tab Retur di halaman Pembelian, form, detail dan cetak bukti, kolom Retur supplier di laporan stok (tabel dan CSV), label log aktivitas.
- Di luar tahap 21 (ditunda): hutang dan pembayaran ke supplier (pelunasan potong tagihan), retur dari PO tertentu dengan batas jumlah diterima, pembatalan retur, status pengiriman, retur offline, foto bukti.

## Tahap 22 — Barang rusak/kedaluwarsa (Selesai)
Mengeluarkan barang rusak atau kedaluwarsa dari stok sebagai kerugian. Rancangan: [api.md](api.md#barang-rusakkedaluwarsa-tahap-22-modul-inventorywriteoff), [data-model.md](data-model.md#barang-rusakkedaluwarsa-tahap-22-selesai), [offline-sync.md](offline-sync.md#laporan-barang-rusakkedaluwarsa-tahap-22), [frontend.md](frontend.md#barang-rusakkedaluwarsa-tahap-22-selesai), [security.md](security.md#barang-rusakkedaluwarsa-tahap-22).

Keputusan pengguna: **kasir melapor, admin menyetujui**; kerugian tampil di **laporan penjualan dan stok**; **retur ke supplier tetap terpisah** (form memberi petunjuk).

- **22a Backend** (Selesai): modul `inventory.writeoff`, model `StockWriteoff`, `POST /api/sync/writeoffs`, `GET/POST /api/writeoffs`, `approve`, `reject`, `stock_movements` `reason = writeoff`, laporan stok dan harian, tindakan log, tes.
- **22b Frontend** (Selesai): Dexie v3 `writeoffQueue`, `sync/writeoffs.ts`, form lapor di Produk, halaman `/rusak`, kartu dan kolom di laporan (tampilan, cetak, CSV), label log.
- Di luar tahap 22 (ditunda): persetujuan oleh orang berbeda dari pelapor, foto bukti, batas kedaluwarsa per produk dan peringatan otomatis, pemusnahan massal, pembatalan persetujuan.

## Tahap 23 — Pengguna aktif dan reset sandi di konsol platform (Selesai)
Platform admin melihat jumlah pengguna **aktif** per tenant dan bisa mengatur ulang sandi owner, admin, atau kasir yang lupa. Rancangan: [api.md](api.md#post-apiplatformtenantsidusersuser_idreset-password-tahap-23), [security.md](security.md#reset-sandi-oleh-platform-tahap-23), [frontend.md](frontend.md#konsol-platform-platform).

Keputusan: sandi sementara **dibuat server** dan tampil sekali (platform admin tidak mengetik sandi pengguna); semua sesi pengguna dicabut; dicatat di log aktivitas tenant.

- **23a Backend** (Selesai): `active_user_count` di daftar dan detail tenant, `users` di detail, `POST /api/platform/tenants/{id}/users/{user_id}/reset-password`, tindakan log `auth.password_reset`, tes.
- **23b Frontend** (Selesai): jumlah pengguna aktif dan rincian peran, kartu Pengguna, tombol Reset sandi, dialog hasil dengan Salin, label log.
- Di luar tahap 23 (ditunda): paksa ganti sandi saat masuk pertama, tautan reset mandiri ("lupa sandi" lewat WhatsApp/email), mengosongkan pembatas login akun yang terkunci.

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
| (masuk Tahap 11) | **Retur / void transaksi** | Dikerjakan sebagai Tahap 11 (retur per barang oleh admin, online). Retur oleh kasir/offline dan penukaran barang tetap ditunda. |
| (masuk Tahap 10) | **Stok opname** | Dikerjakan sebagai Tahap 10 (sesi opname). Koreksi cepat per produk tanpa sesi tetap ditunda. |
| (masuk Tahap 12) | **Ganti sandi mandiri dan kelola kasir** | Kelola kasir sudah ada (tahap 7d, halaman Pengguna); ganti sandi mandiri dikerjakan sebagai Tahap 12. Pencabutan token dan "lupa sandi" tetap ditunda. Lihat "Yang belum ada" di [security.md](security.md#yang-belum-ada-catat-sebelum-dibangun). |
| (masuk Tahap 15) | **Log aktivitas** (versi server) | Menutup risiko yang diterima di [security.md](security.md): cetak ulang struk, impor produk, transaksi dengan harga yang dipilih sendiri, dan void/ubah harga tidak berjejak. |
| (masuk Tahap 8) | **Supplier dan PO** | Dikerjakan sebagai Tahap 8. Hutang/pembayaran supplier tetap ditunda; retur ke supplier dikerjakan di Tahap 21. |
| Sedang | **Pengelolaan kategori sebagai tabel** | Versi ringan (rapikan teks di server) dikerjakan sebagai Tahap 14. Tabel kategori, ganti nama massal, dan gabung kategori tetap ditunda. |
| Rendah | **Promo, member/poin** | Tambahan untuk pelanggan; belum mendesak. |
| Rendah | **Printer ESC/POS langsung** | `window.print()` cukup untuk MVP. |
| (masuk Tahap 7) | **Multi-cabang** | Dikerjakan sebagai bagian multi-tenant tahap 7. Laporan gabungan lintas cabang dan katalog bersama tetap ditunda. |

Catatan: pencabutan token/sesi dikerjakan di Tahap 16.

## Tahap 24 — Masa aktif langganan (Selesai)
Usaha bisa berlangganan bulanan atau tahunan dengan tanggal mulai dan berakhir yang diatur platform admin. Rancangan: [api.md](api.md#put-apiplatformtenantsid), [data-model.md](data-model.md), [security.md](security.md#isolasi-tenant-tahap-7), [frontend.md](frontend.md#masa-aktif-langganan-tahap-24).

Keputusan: masa tenggang 3 hari setelah berakhir (banner merah, masih bisa dipakai), lewat itu diperlakukan seperti ditangguhkan; banner kuning H-7 untuk semua pengguna usaha dan penanda di daftar konsol platform; tanggal berakhir terisi otomatis dari paket + tanggal mulai tetapi bisa diubah; tombol Perpanjang; opsi Tanpa batas.

- **24a Backend:** kolom `plan/subscription_start/subscription_end`, status langganan, penegakan di `TenantGuard`/login/ganti toko, `PUT` tenant, sesi, log `subscription.update`, tes.
- **24b Frontend:** `lib/subscription.ts`, `SubscriptionBanner`, kartu Langganan dan penanda daftar di konsol platform.
- Di luar tahap 24 (ditunda): tagihan dan pembayaran otomatis, notifikasi email/WhatsApp, perpanjangan mandiri oleh owner, mengisi langganan saat membuat tenant.
