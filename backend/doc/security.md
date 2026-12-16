# Keamanan dan Hak Akses

Kode: [middleware.go](../internal/middleware/middleware.go), [handlers/auth.go](../internal/handlers/auth.go), [handlers/user.go](../internal/handlers/user.go), [frontend/src/lib/localAuth.ts](../../frontend/src/lib/localAuth.ts).

## Peran

| Aksi | owner (tahap 7) | admin | cashier |
| --- | --- | --- | --- |
| Lihat produk, profil toko | ya | ya | ya |
| Tambah/ubah/hapus produk | ya | ya | tidak |
| Kelola pengguna | ya (semua) | tidak (tahap 7; sebelumnya ya) | tidak |
| Kelola toko (tambah/ubah toko tenant) | ya | tidak | tidak |
| Transaksi/kasir | ya | ya | ya |
| Laporan, barang masuk, impor | ya | ya | tidak |

Pada tabel ini `owner` mencakup semua hak `admin`. Peran tenant berlaku **per toko aktif** (lihat toko aktif di token), kecuali kelola pengguna dan toko yang berlaku untuk seluruh tenant. Peran platform (`platform admin`) terpisah total dari peran tenant: lihat [Isolasi tenant](#isolasi-tenant-tahap-7).

Hak akses **ditegakkan di server** (`RequireRole`). Menyembunyikan tombol di UI hanya kenyamanan, bukan pengaman.

## Autentikasi

- Login `POST /api/auth/login` dengan **kode usaha** + username + sandi (tahap 7). Sandi admin/owner minimal 8 karakter; PIN kasir minimal 6 karakter (sejak 2026-12-17; sebelumnya 4). PIN yang sudah ada tetap berlaku sampai diganti.
- Disimpan bcrypt (`DefaultCost`). Respons login memakai pesan sama untuk "user tidak ada" dan "sandi salah", dan tetap menjalankan bcrypt dummy agar waktu respons seragam.
- **Batas percobaan:** 5 gagal per menit per `tenant|username|IP` (tahap 7; sebelumnya `username|IP`) → `429`. Penting karena PIN pendek. Disimpan di memori proses (hilang saat restart; belum cocok untuk banyak instance). Dilengkapi bucket per akun dan per pengguna: lihat [Pembatas laju (tahap 19)](#pembatas-laju-tahap-19). IP dari `RemoteAddr` saja, **bukan** `X-Forwarded-For` (bisa dipalsukan). Bila nanti di belakang reverse proxy, ubah dengan sengaja dan catat di sini.
- JWT HS256, berlaku 8 jam (satu shift; sebelumnya 12 jam; berlaku juga untuk token konsol platform), klaim: `sub` (user id), `tid` (tenant id, tahap 7), `sid` (store id aktif), `role`, `aud` (`tenant` atau `platform`, tahap 7). Hanya HS256 yang diterima (`WithValidMethods`), token `alg:none` ditolak.
- `JWT_SECRET` wajib minimal 32 karakter; server tidak mau start bila kurang. Nilai dibaca dari environment atau `backend/.env` (environment menang). `.env` ada di `.gitignore`; jangan di-commit dan jangan ditempel ke tiket/chat.
- Sebelum tahap 7: admin pertama dibuat dari `ADMIN_PASSWORD` hanya bila belum ada admin. **Sejak tahap 7** seed ini dihapus: database kosong hanya membuat platform admin dari `PLATFORM_ADMIN_USERNAME`/`PLATFORM_ADMIN_PASSWORD` (bila belum ada); tenant dan owner pertama dibuat lewat konsol platform. Setelah platform admin ada, variabel ini diabaikan.

## Pengiriman transaksi (`POST /api/sync/transactions`)

- Dibuka untuk admin dan kasir. **Model kepercayaan:** semua staf toko yang login dipercaya mengirim transaksi, termasuk milik kasir lain, karena satu perangkat dipakai bergantian. Pengirim selalu dicatat di `sales.synced_by` untuk audit.
- Server **tidak mempercayai total dari klien**: ia memeriksa ulang aritmetika (subtotal, diskon, total, pembayaran, kembalian) dan menolak yang tidak cocok. Harga dan nama pada transaksi adalah salinan dari perangkat (sengaja, agar riwayat tidak berubah); server tidak membandingkannya dengan harga produk saat ini.
- Risiko yang diterima di MVP: staf yang berniat buruk bisa mengirim transaksi dengan harga yang ia pilih sendiri atas nama kasir lain. Mitigasi: `synced_by`, `device_id`, dan `created_at` tersimpan; log aktivitas/pengendalian harga: setelah MVP.
- Idempotensi lewat `id` UUID dan unique `receipt_no` per toko mencegah transaksi ganda.
- Batas: ≤ 100 transaksi per permintaan, ≤ 200 item per transaksi, body ≤ 1 MiB.

## Isolasi toko

`store_id` selalu diambil dari token, tidak dari body/query. Setiap query data menyertakan `store_id`. Akses ke ID milik toko lain menghasilkan `404`.

## Isolasi tenant (tahap 7)

**Status: Selesai (7a sampai 7e): token, `TenantGuard`, `RequireFeature`, login kode usaha, konsol platform dan `PlatformAuth`.** Model: banyak tenant dalam satu database. Prinsip: **tenant tidak pernah ditentukan klien selain saat login**, dan toko aktif tidak bisa diganti tanpa pemeriksaan server.

- **Penerbitan token:** `sid` hanya diterbitkan bila toko itu milik `tid` dan pengguna berhak mengaksesnya (`owner`: semua toko aktif tenant; `admin`/`cashier`: toko di `user_stores`). Ganti toko lewat `POST /api/auth/switch-store` menerbitkan token baru setelah pemeriksaan yang sama.
- **`TenantGuard`** (middleware setelah `Auth`) pada **setiap permintaan** memastikan: tenant `active` (bila `suspended`: `403` "Akun usaha Anda ditangguhkan. Hubungi Kasirgesit."), dan toko `sid` milik `tid` serta aktif. Hasil pemeriksaan di-cache di memori proses 30 detik, sehingga penangguhan, penonaktifan toko, dan perubahan fitur berlaku paling lambat 30 detik (cache per proses; saat server lebih dari satu instance, ganti dengan cache bersama atau tanpa cache).
- **Masa langganan (tahap 24):** `TenantGuard`, `Login`, dan `SwitchStore` menolak `403` bila tanggal berakhir langganan sudah lewat lebih dari 3 hari (masa tenggang). Dihitung dengan jam server tiap permintaan (bukan dari cache), zona Asia/Jakarta, hari berakhir inklusif. Tanpa tanggal berakhir = tanpa batas. Hanya platform admin yang bisa mengubahnya. Banner di klien hanya pengingat; klien offline memakai tanggal perangkat, penegakan sebenarnya di server saat sinkron.
- **Fitur:** `RequireFeature("kunci")` menolak dengan `403` bila fitur tidak aktif untuk tenant. Penegakan di server; menyembunyikan menu di UI hanya kenyamanan.
- **Pengguna:** `username` unik per tenant. Login dengan kode usaha yang salah dan sandi yang salah memberi pesan sama (tidak membocorkan keberadaan tenant), dan bcrypt dummy tetap dijalankan.
- **Token platform** (`aud = platform`) hanya diterima `PlatformAuth` di `/api/platform/*`; token tenant (`aud = tenant`) ditolak di sana, dan sebaliknya (`401`). Token lama tanpa `aud`/`tid` (diterbitkan sebelum rilis tahap 7) ditolak sehingga pengguna harus masuk ulang.
- **Konsol platform** hanya online, pembatas percobaan login terpisah (kunci `platform|username|IP`), sandi minimal 12 karakter. Platform admin tidak melihat data transaksi tenant; hanya mengelola tenant, batas, status, dan modul.
- **Risiko yang diterima:** satu `JWT_SECRET` untuk semua tenant dan platform (pemisahan lewat `aud`); tidak ada Row-Level Security Postgres di tahap ini (dipertimbangkan kemudian sebagai pagar tambahan); pencabutan sesi dari server belum ada (penangguhan tenant efektif lewat `TenantGuard`, bukan dengan mencabut token).
- **Tes wajib** (`go test`, `TEST_DB_DSN`): token tenant A tidak bisa membaca/menulis data tenant B (`404`); `sid` bukan milik `tid` ditolak; tenant ditangguhkan `403`; fitur mati `403`; token platform dan tenant tidak saling berlaku.

## Input

- Body maks 1 MiB, field tak dikenal ditolak.
- Pencarian `LIKE` meng-escape `%`, `_`, `\`.
- Semua akses DB lewat GORM dengan parameter (tanpa string SQL gabungan dari input).

## CORS

Hanya origin di `CORS_ORIGINS` (default `http://localhost:5173`) yang mendapat header CORS. Origin lain tidak diberi header apa pun. Saat frontend disajikan dari origin yang sama (produksi, satu binary) CORS tidak dipakai.

## Sisi browser: keputusan dan risiko

| Data | Disimpan di | Risiko / catatan |
| --- | --- | --- |
| JWT | `localStorage` | Bisa dibaca skrip bila ada XSS. Mitigasi: tidak ada `dangerouslySetInnerHTML`, React meng-escape; tinjau ulang bila menambah konten HTML dari luar. Perlu offline, jadi cookie httpOnly tidak dipakai di MVP. |
| Hash kredensial | IndexedDB | PBKDF2-SHA256 210.000 iterasi + salt acak per akun. Pelaku yang punya akses ke perangkat bisa mencoba menebak PIN pendek secara offline (PIN baru minimal 6 karakter mempersulit ini 100 kali dibanding 4 angka); karena itu perangkat kasir harus dilindungi (kunci layar OS, akun OS tersendiri). Batas percobaan **tidak** berlaku untuk verifikasi offline. |
| Data produk | IndexedDB | Tidak rahasia, tetapi memuat harga beli. Dipakai kasir; pertimbangkan menyembunyikan `cost_price` dari kasir sebelum multi-toko. |

Keluar (logout) menghapus token dan user sesi, tetapi **tidak** menghapus data lokal dan hash kredensial (agar kasir lain bisa masuk offline di perangkat yang sama).

**Tahap 7:** data lokal dipisah per tenant dan toko (database Dexie per toko) dan hash kredensial berkunci `kodeusaha|username`, sehingga perangkat yang dipakai bergantian antar toko/tenant tidak mencampur data ([offline-sync.md](offline-sync.md#pemisahan-data-per-toko-tahap-7)). Perangkat yang dipakai bersama antar-usaha berbeda tetap menyimpan data kedua usaha secara lokal; kunci layar OS tetap diperlukan.

## Transport

Produksi wajib HTTPS (sertifikat dan blok TLS ditulis `certbot --nginx` di server; HSTS opsional ditambahkan di nginx; lihat [deployment.md](deployment.md)). Server menambah header `X-Content-Type-Options`, `X-Frame-Options: DENY`, `Referrer-Policy`, dan `Content-Security-Policy` ketat pada semua jawaban. Dengan `TRUSTED_PROXY=true` (hanya bila `app` tidak bisa dijangkau langsung dari internet) alamat klien untuk pembatas login diambil dari entri terakhir `X-Forwarded-For`, yang diatur nginx dengan `proxy_set_header X-Forwarded-For $remote_addr;`; tanpa itu dipakai alamat sambungan langsung. Bila Cloudflare berada di depan nginx (tahap 19c), IP klien dipulihkan dari `CF-Connecting-IP` hanya untuk sambungan dari rentang Cloudflare (`scripts/cloudflare-realip.sh`), dan server wajib dikunci agar hanya menerima 80/443 dari rentang itu; selain itu pembatas per IP (nginx maupun login) menganggap semua pengguna satu IP, dan klien bisa melewati Cloudflare. Rincian: [deployment.md](deployment.md#cloudflare-di-depan-nginx-tahap-19c). Service worker dan WebCrypto (`crypto.subtle`, dipakai login offline) hanya tersedia di konteks aman (HTTPS atau `localhost`).

## Cetak ulang struk (tahap 5c)

- Admin dan kasir boleh mencetak ulang struk transaksi di perangkat ini. Salinan **ditandai "CETAK ULANG"** dan memuat waktu cetak ulang. Sejak tahap 17 setiap cetak ulang masuk antrean di perangkat dan dikirim ke server saat tersambung (`POST /api/sync/activity`), lalu tampil di log aktivitas owner. Risiko yang diterima: perangkat yang tidak pernah tersambung tidak melaporkan; staf yang menghapus data browser sebelum sinkron menghilangkan peristiwa yang belum terkirim; pelaku dan waktu cetak berasal dari perangkat (pelaku divalidasi sebagai pengguna aktif usaha ini, waktu catat adalah waktu server menerima).
- Hanya membaca data lokal; tidak ada endpoint server baru.

## Shift dan laporan (tahap 5)

- `POST /api/sync/shifts` mengikuti model kepercayaan yang sama dengan transaksi: staf toko mana pun boleh mengirim, pengirim dicatat di `shifts.synced_by`. `store_id` selalu dari token. Shift tertutup tidak bisa diubah lagi (mencegah mengubah selisih kas belakangan).
- `expected_cash` dan `counted_cash` adalah angka dari perangkat dan **tidak diverifikasi server** (risiko yang diterima di MVP; selisih tetap terlihat di laporan).
- `GET /api/reports/daily` hanya admin karena memuat harga modal dan laba.

## Barang masuk dan impor (tahap 5b)

- Kedua endpoint hanya admin; `store_id` dari token. Impor memakai batas 1000 baris dan body ≤ 1 MiB (batas `httpx.Decode`), semua dalam satu transaksi database.
- Parsing CSV terjadi di klien; server tetap memvalidasi ulang setiap baris (klien tidak dipercaya).
- Risiko yang diterima: impor dengan barcode sama menimpa nama/harga produk yang ada (disengaja, itu fungsi impor); stok tidak pernah ditimpa oleh impor. Belum ada log aktivitas siapa mengimpor apa.

## Supplier dan PO (tahap 8)
- Hanya `owner`/`admin` dengan modul `purchasing` aktif (`403` bila mati); kasir tidak melihat menunya. Semua query difilter `store_id` dari token; `supplier_id`, `product_id`, dan `item_id` dari klien selalu diperiksa milik toko ini.
- Penerimaan barang (`/receive`) menambah stok dan **mengganti harga beli produk** dengan harga di PO. Admin bisa menaikkan stok dengan membuat dan menerima PO fiktif. Risiko yang diterima di MVP: sama dengan Barang masuk (tahap 5b); belum ada log aktivitas, tetapi tiap penerimaan tercatat di `stock_movements` (`ref_id` = PO, `note` memuat nomor PO) dan PO menyimpan `created_by`, sehingga bisa ditelusuri.
- Perlindungan klik ganda: baris PO dikunci saat penerimaan dan qty dibatasi sisa pesanan, sehingga pengiriman ganda tidak menambah stok melebihi pesanan.

## Stok opname (tahap 10)
- Hanya `owner`/`admin` dengan modul `inventory.opname` aktif (`403` bila mati); kasir tidak melihat menunya. Semua query difilter `store_id` dari token; `product_id` dari klien selalu diperiksa milik toko ini.
- Opname **mengubah stok langsung** tanpa bukti fisik: admin bisa menaikkan stok dengan menghitung angka fiktif. Risiko yang diterima di MVP (sama dengan Barang masuk dan PO); belum ada log aktivitas, tetapi opname menyimpan `created_by`, `completed_by`, `completed_at`, dan tiap penyesuaian tercatat di `stock_movements` (`reason = adjustment`, `ref_id` = opname, `note` = nomor), sehingga bisa ditelusuri. Opname yang sudah `completed` tidak bisa diubah atau dibatalkan.
- Perlindungan klik ganda: baris opname dikunci saat `complete` dan hanya `draft` yang diproses, sehingga penyesuaian tidak diterapkan dua kali.

## Barang rusak/kedaluwarsa (tahap 22)
- **Pemisahan tugas:** kasir hanya bisa **melapor** (`POST /api/sync/writeoffs`), yang tidak mengubah stok; hanya `owner`/`admin` bisa menyetujui, menolak, mencatat langsung, atau melihat daftar. Menyetujui laporan sendiri tetap mungkin bagi admin (dicatat di log aktivitas dengan pelaku).
- Nilai kerugian dihitung server dari `products.cost_price`; klien tidak mengirim harga. `store_id` dari token; produk dan id milik toko lain ditolak. Pelapor harus pengguna aktif usaha yang sama (pola `POST /api/sync/activity`; waktu perangkat hanya informasi, waktu resmi `created_at`).
- Fitur dijaga `RequireFeature("inventory.writeoff")`. Setiap laporan, persetujuan, dan penolakan masuk log aktivitas. Risiko diterima: pelapor dan penyetuju bisa orang yang sama (admin); pembatasan lebih jauh (dua orang) belum ada.

## Retur ke supplier (tahap 21)
- Hanya `owner`/`admin` dengan modul `purchasing` aktif (`403` bila mati); kasir tidak melihat menunya dan tidak bisa memanggil endpoint. Semua query difilter `store_id` dari token; `supplier_id` dan `product_id` dari klien selalu diperiksa milik toko ini.
- **Harga dan nilai dihitung server** (`unit_cost` = harga beli produk saat ini); klien hanya mengirim supplier, produk, jumlah, dan alasan. Jumlah dibatasi stok sehingga retur tidak membuat stok minus.
- Perlindungan klik ganda dan kirim ulang: `id` retur dibuat klien dan idempoten; produk dikunci saat retur sehingga dua retur serentak tidak melampaui stok.
- Risiko yang diterima: admin bisa mencatat retur fiktif untuk menyembunyikan selisih stok (mengurangi stok tanpa barang benar-benar keluar). Mitigasi: setiap retur menyimpan `created_by`, `created_at`, supplier, alasan, dan menulis kartu stok (`reason = supplier_return`, `ref_id` = retur), serta dicatat ke log aktivitas (`supplier_return.create`) yang hanya bisa dibaca owner.

## Retur penjualan (tahap 11)
- Hanya `owner`/`admin` dengan modul `sales.returns` aktif (`403` bila mati); kasir tidak melihat menunya dan tidak bisa memanggil endpoint. Semua query difilter `store_id` dari token; `sale_id`, `sale_item_id`, dan `shift_id` dari klien selalu diperiksa milik toko ini.
- **Nilai retur dihitung server** dari baris struk (harga, diskon, jumlah); klien hanya mengirim barang, jumlah, dan penanda masuk-stok. Jumlah dibatasi sisa yang belum diretur sehingga total retur tidak pernah melebihi total struk.
- Perlindungan klik ganda dan kirim ulang: `id` retur dibuat klien dan idempoten, baris struk dikunci saat retur, dan jumlah dibatasi sisa.
- Risiko yang diterima di MVP: admin bisa meretur struk fiktif atau menandai barang "masuk stok" tanpa pemeriksaan fisik (menaikkan stok dan mengurangi omzet). Belum ada log aktivitas, tetapi setiap retur menyimpan `created_by`, `created_at`, struk asal, alasan, dan menulis kartu stok (`reason = return`, `ref_id` = retur), sehingga bisa ditelusuri.

## Ganti sandi sendiri (tahap 12)
- `POST /api/auth/change-password` untuk semua peran; mengubah **hanya** sandi milik pengguna di token (`sub`), tidak ada ID dari klien.
- Wajib menyertakan sandi lama (melindungi dari perangkat yang ditinggal dalam keadaan masuk). Salah sandi lama dihitung ke pembatas login (5/menit per tenant+username+IP) dan memakai pesan yang sama untuk semua kegagalan sandi.
- Aturan panjang sama dengan pengelolaan pengguna (admin/owner 8, PIN kasir 6); maksimal 72 byte karena bcrypt.
- Setelah sandi diganti, token di perangkat lain dicabut (tahap 16). Sisa risiko: login **offline** di perangkat lain tetap menerima sandi lama sampai perangkat itu terhubung ke server (hash lokal hanya diperbarui di perangkat yang mengganti); begitu online, token ditolak dan pengguna harus masuk dengan sandi baru.
- Pemilik yang lupa sandi masih dibantu platform admin; admin/kasir dibantu owner lewat halaman Pengguna. **Tahap 23:** platform admin kini bisa mengatur ulang sandi siapa pun (owner, admin, kasir) lewat konsol platform, lihat [Reset sandi oleh platform](#reset-sandi-oleh-platform-tahap-23).

## Pencabutan sesi (tahap 16)
- Token memuat `tv` (versi sesi) dari `users.token_version`. `TenantGuard` dan `switch-store` menolak token yang `tv`-nya berbeda dari database atau yang penggunanya nonaktif (sebelumnya token pengguna nonaktif tetap berlaku sampai kedaluwarsa). Rincian pemicu: [api.md](api.md#pencabutan-sesi-tahap-16).
- Pemicu: ganti sandi sendiri, `POST /api/auth/logout-all`, dan owner mengganti sandi, peran, status, atau akses toko pengguna. Perangkat yang melakukan ganti sandi/logout-all menerima token baru.
- Cache pengguna di `TenantGuard` (30 detik) dikosongkan seketika saat versi berubah di proses yang sama. Bila server dijalankan sebagai beberapa proses, pencabutan di proses lain berlaku paling lambat 30 detik.
- Tidak tercakup: sesi **offline** di perangkat (login offline memakai hash lokal, tanpa server) baru berakhir saat perangkat terhubung; token platform admin (konsol platform) tidak berversi; owner/admin tidak bisa mencabut sesi pengguna lain tanpa mengganti sandi atau menonaktifkannya.

## Log aktivitas (tahap 15)
- Server mencatat tindakan sensitif (produk, harga, stok, impor, PO, opname, retur, pengguna, toko, ganti sandi) ke `activity_logs` dengan pelaku, peran, toko, dan waktu dari **token**, bukan dari input klien. Daftar tindakan: [api.md](api.md#log-aktivitas-tahap-15).
- Hanya `owner` yang bisa membaca (`GET /api/activity-logs`, difilter `tenant_id`); aplikasi tidak punya jalur mengubah atau menghapus catatan **kecuali pemangkasan otomatis oleh server** (tahap 18): catatan lebih tua dari 6 bulan (`ACTIVITY_RETENTION_DAYS`, bawaan 183 hari) dihapus setiap hari, tanpa tombol atau endpoint yang bisa dipicu pengguna, sehingga tidak ada cara bagi staf maupun owner untuk menghapus catatan tertentu lebih awal. Owner bisa mengunduh CSV (`GET /api/activity-logs/export`); unduhan itu sendiri dicatat (`activity.export`). Hasil ekspor adalah salinan di luar kendali aplikasi: simpan dengan wajar. Ringkasan tidak memuat sandi, hash, atau token.
- Best-effort: kegagalan menulis log tidak menggagalkan tindakan. Tabel diubah langsung di database oleh orang yang punya akses server tetap mungkin; log ini mencegah penyalahgunaan oleh staf aplikasi, bukan oleh operator server.
- **Tahap 17 menambah:** login berhasil (`auth.login`, dengan alamat IP) dan penguncian akun (`auth.login_locked`, sekali saat kegagalan ke-5; kegagalan biasa **tidak** dicatat agar tabel tidak dibanjiri penebak sandi), serta cetak ulang struk dari perangkat (`receipt.reprint`). Alamat IP hanya terbaca oleh owner dan ikut aturan `TRUSTED_PROXY`.
- **Belum tercakup:** transaksi penjualan dengan harga pilihan sendiri (sudah terlihat di data transaksi: `synced_by`, `device_id`), kegagalan login biasa, dan pembatalan transaksi (belum ada fiturnya; retur tercatat).

## Reset sandi oleh platform (tahap 23)
- Hanya `PlatformAuth` (`aud = platform`, platform admin aktif) yang bisa memanggil `POST /api/platform/tenants/{id}/users/{user_id}/reset-password`; pengguna dicari dengan `id` **dan** `tenant_id` dari URL, jadi pengguna tenant lain `404`.
- Sandi sementara dibuat server dengan `crypto/rand` (owner/admin 12 karakter tanpa karakter yang mirip, kasir PIN 6 angka), di-hash bcrypt, dan hanya dikembalikan sekali (`Cache-Control: no-store`); tidak masuk log aplikasi maupun log aktivitas. Semua sesi pengguna dicabut (`token_version` naik), sehingga token lama (termasuk yang dicuri) tidak berlaku lagi.
- Setiap reset masuk log aktivitas tenant (`auth.password_reset`): siapa (pengelola platform), siapa yang direset, kapan. Pembatas login akun yang sedang terkunci tidak dikosongkan (isinya pulih sendiri dalam beberapa menit).
- **Risiko yang diterima:** pengelola platform bisa masuk sebagai pengguna mana pun dengan mereset sandinya, tetapi pengguna asli langsung kehilangan akses dan tenant melihatnya di log aktivitas; sandi sementara disampaikan pengelola ke pengguna lewat jalur sendiri (WhatsApp dsb.) dan **belum ada paksaan mengganti sandi** saat masuk pertama (pengguna diminta mengganti di Pengaturan, tahap 12); identitas pemohon (pengguna benar-benar lupa, bukan orang lain) diverifikasi manual oleh pengelola.

## Pembatas laju (tahap 19)
Tujuan: satu pelaku yang dibatasi tidak membawa serta pengguna lain yang kebetulan berbagi alamat IP (wifi toko, NAT operator seluler). Karena itu bucket dikunci pada identitas yang lebih sempit daripada IP, dan batas per IP hanya jaring pengaman longgar. Semua memakai **token bucket** (kapasitas = burst, isi ulang tetap per detik).

| Lapis | Kunci | Perilaku |
| --- | --- | --- |
| Pengguna terautentikasi (semua `/api/*` bertoken tenant) | `sub` token (ID pengguna) | Kapasitas `RATE_USER_BURST` (bawaan 120), isi ulang `RATE_USER_PER_SEC` (bawaan 20/dtk). Habis: `429` + `Retry-After`. Kasir lain di IP yang sama tidak terdampak. `0` pada salah satu = nonaktif. |
| Login (`/api/auth/login`, `/api/platform/auth/login`) | `tenant\|username` (platform: `platform\|username`) | Bucket kegagalan: kapasitas 20, isi ulang 1 per 10 dtk. Hanya **kegagalan** yang memakai token. Habis: `429` + `Retry-After` (dihitung dari sisa waktu isi ulang). Melawan penyerang yang berganti-ganti IP. Pembatas lama `tenant\|username\|IP` (5 gagal/menit) tetap berlaku. |
| Per IP (nginx) | `$binary_remote_addr` | `/api/auth/` dan `/api/platform/auth/`: 60 permintaan/menit, burst 30. `/api/` lainnya: 20/dtk, burst 300. Hanya menangkap banjir yang jelas tidak wajar; wifi toko berisi banyak kasir tidak boleh tersentuh. Respons `429`. |

Aturan dan risiko yang diterima:
- **Bucket login tidak mengunci akun, hanya melambatkan.** Risiko tersisa: orang luar yang terus menebak bisa menghabiskan bucket `tenant|username` korban sehingga login korban ikut tertolak sementara. Mitigasi: **IP yang pernah berhasil masuk ke akun itu dalam 30 hari terakhir dikecualikan** dari bucket akun (tetap kena pembatas `tenant|username|IP`), sehingga pemilik dari tokonya sendiri tidak terkunci oleh penyerang dari luar. Daftar IP dikenal disimpan di memori (maks 50.000 entri, yang tertua dibuang); hilang saat restart, dan setelah itu pemilik hanya menunggu isi ulang bucket.
- **Panjang kunci dibatasi (2026-12-19):** login tenant menolak `tenant_code` atau `username` lebih dari 64 karakter, dan login platform menolak `username` lebih dari 64, dengan `400` sebelum kunci pembatas atau baris log dibuat. Tanpa batas ini penyerang tanpa login bisa menahan string sampai 1 MiB per permintaan di peta pembatas dan di log.
- **Pembatas `tenant|username|IP` memesan slot secara atomik (2026-12-19):** setiap percobaan masuk (login tenant, login platform, ganti sandi) memesan satu slot sebelum bcrypt dijalankan, bukan baru dicatat setelah gagal. Sebelumnya cek dan pencatatan terpisah oleh bcrypt (~60 ms), sehingga rentetan permintaan paralel bisa melewati 5 tebakan per menit. Sekarang paling banyak 5 tebakan per menit per kunci, sebanyak apa pun yang dikirim paralel. Login berhasil mengosongkan slot kunci itu; permintaan yang ditolak bucket akun (`guard`) mengembalikan slotnya. Bucket akun (`LoginGuard`) tetap dicatat setelah bcrypt, sehingga rentetan paralel bisa melebihi kapasitasnya sedikit (sebatas jumlah permintaan yang bcrypt-nya sedang berjalan); bucket ini hanya pelambat, bukan penjaga utama.
- Semua bucket di memori proses: hilang saat restart dan belum cocok untuk banyak instance (sama seperti pembatas login lama). Entri bucket yang sudah penuh kembali dibersihkan berkala sehingga memori tidak tumbuh tanpa batas (memperbaiki kelemahan peta pembatas login yang hanya dibersihkan saat kunci sama diakses lagi).
- Bucket pengguna dihitung setelah token terverifikasi, sebelum `TenantGuard`; permintaan tanpa token hanya dibatasi nginx.
- Log server tidak lagi memuat nilai parameter SQL (`ParameterizedQueries`) dan tidak mencatat "record not found" sebagai galat, agar username, barcode, dan data pelanggan tidak bocor ke log.
- nginx: `server_tokens off` (versi tidak diumumkan). HSTS ditambahkan di blok 443 setelah certbot (lihat [deployment.md](deployment.md#nginx-dan-https)).

## Integritas harga dan token (tahap 20)
- **Harga modal tidak dipercaya dari klien:** `cost_price` baris penjualan diambil server dari produk, jadi laporan laba tidak bisa dimanipulasi dari perangkat. Harga jual dari klien tetap diterima (katalog offline bisa basi), tetapi harga **di bawah** harga produk saat ini dicatat ke log aktivitas (`sale.price_below`) agar owner bisa menelusurinya. Risiko yang tersisa: kasir yang menurunkan harga sedikit di bawah harga produk dan owner yang tidak membaca log.
- **Token wajib punya `exp`:** `Auth` dan `PlatformAuth` menolak token tanpa waktu kedaluwarsa (`jwt.WithExpirationRequired`).

## Log sistem (tahap 20)
Peristiwa sistem ditulis dengan **logrus**: konsol (stdout, semua tingkat Info ke atas, terbaca lewat `docker compose logs`) dan **berkas** `LOG_FILE` (hanya **Warn, Error, Fatal, Panic**, format JSON satu baris per peristiwa, dirotasi otomatis: 20 MB, 5 cadangan, 30 hari, dikompres). Isi: galat database dan sinkron, panic (dengan stack trace), 5xx, `429` (pembatas laju), akun terkunci, kegagalan menulis log aktivitas, query lambat (> 500 ms). **Tidak boleh** memuat sandi, PIN, token, atau isi body; pesan memuat metode, path (tanpa query string), status, dan alamat IP. Ini terpisah dari log aktivitas pengguna (tabel `activity_logs`, tahap 15): log sistem untuk pengelola server, tidak bisa dibaca lewat aplikasi. Berkas dibuat dengan izin `0600` dan hanya bisa dibaca pemilik proses.

## Pemeriksaan kerentanan dependensi
Sebelum rilis jalankan `govulncheck ./...` di `backend/` dan `npm audit --omit=dev` di `frontend/`. Temuan di pustaka standar Go diperbaiki dengan menaikkan versi Go (`go.mod` dan `FROM golang:...` di Dockerfile), bukan `go get`. Pemeriksaan 2026-12-13: Go 1.27.4 memuat GO-2026-7052 dan GO-2026-7038 (dipanggil kode kita); diperbaiki dengan Go 1.27.5. Catat setiap temuan yang sengaja tidak diperbaiki di sini beserta alasannya.

## Yang belum ada (catat sebelum dibangun)

