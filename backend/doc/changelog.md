# Changelog

Catat **setiap** perubahan di sini, terbaru di atas. Entri dibuat berstatus `Direncanakan` sebelum kode ditulis, lalu diubah menjadi `Selesai` (lihat [dev-workflow.md](dev-workflow.md)). Template entri ada di akhir dokumen itu.

### 2026-12-19 — Pembatas login memesan slot secara atomik (Selesai)
- Dari audit keamanan: cek `allow` dan pencatatan `fail` terpisah oleh bcrypt sehingga rentetan paralel bisa melewati 5 tebakan per menit per akun+IP (PIN 6 karakter paling terpapar). Slot kini dipesan sebelum bcrypt di login tenant, login platform, dan ganti sandi.
- Dokumen diubah: security.md.

### 2026-12-19 — Batas panjang kode usaha dan username saat login (Selesai)
- Dari audit keamanan: `tenant_code` dan `username` login tidak dibatasi sehingga bisa menjadi kunci pembatas di memori dan baris log berukuran besar. Server menolak lebih dari 64 karakter dengan `400` sebelum kunci dibuat, di login tenant dan platform.
- Dokumen diubah: api.md, security.md.

### 2026-12-17 — PIN kasir minimal 6 karakter (Selesai)
- Dari tinjauan keamanan: PIN 4 angka bisa ditebak offline dari hash di IndexedDB perangkat yang dicuri. Pembuatan/ubah pengguna dan ganti PIN sendiri kini mewajibkan minimal 6 karakter (server dan klien). PIN lama tetap bisa dipakai masuk sampai diganti; login tidak berubah.
- Dokumen diubah: security.md, api.md.

### 2026-12-18 — Barcode otomatis di form produk (Selesai)
- Tombol **Buat otomatis** di kolom Barcode untuk barang tanpa barcode: EAN-13 berawalan 200 (pemakaian internal), angka acak, angka cek, dicek unik terhadap produk di perangkat. Hanya klien (`lib/barcode.ts`); server tidak berubah.
- Dokumen diubah: frontend.md, api.md.

### 2026-12-18 — Tahap 24: Masa aktif langganan (Selesai)
- Hasil akhir: status dihitung server (`subscription_state`, `days_left`) dan klien (`lib/subscription.ts`); log `subscription.update` (label "Langganan diatur oleh pengelola"); `PUT` tenant tanpa field langganan tidak mengubahnya. Tes: `tenancy/subscription_test.go`, `handlers/subscription_test.go`, `lib/subscription.test.ts`. Belum diuji di browser.
- Tenant punya paket (bulanan/tahunan), tanggal mulai, dan tanggal berakhir yang diatur di konsol platform (akhir terisi otomatis, bisa diubah, tombol Perpanjang, opsi Tanpa batas). Banner kuning H-7 sampai hari berakhir untuk semua pengguna usaha, penanda di daftar tenant; masa tenggang 3 hari (banner merah), setelah itu diblokir seperti ditangguhkan.
- Dokumen diubah: api.md, data-model.md, security.md, frontend.md, offline-sync.md, roadmap.md, README.md.

### 2026-12-17 — Tahap 23: Pengguna aktif dan reset sandi di konsol platform (Selesai)
- Konsol platform menampilkan jumlah pengguna **aktif** (bukan semua) per tenant, rincian per peran, dan daftar pengguna. Tombol **Reset sandi** untuk owner, admin, atau kasir yang lupa: `POST /api/platform/tenants/{id}/users/{user_id}/reset-password` membuat sandi sementara acak, tampil sekali, mencabut semua sesi pengguna, dan tercatat di log aktivitas tenant (`auth.password_reset`). Tanpa tabel baru.
- Dokumen diubah: api.md, security.md, frontend.md, roadmap.md, README.md.

### 2026-12-16 — Chip filter sejajar penuh di HP (Selesai)
- Filter status PO (6 pilihan) membungkus tidak rata di HP. `Chips` di < 640px: 1-3 pilihan membagi lebar sama rata satu baris; 4 pilihan 2 kolom dan 5 atau lebih 3 kolom, semua berukuran sama dengan jarak sama (rata kiri-kanan); padding horizontal 8px di HP agar "Dibatalkan" muat. Akar masalah "chip di kiri": filter status berada langsung di baris flex sehingga lebarnya hanya selebar isi; kini `Chips` `max-sm:w-full`. Berlaku untuk semua chip (Pembelian, Rusak, Laporan, dst.). Hanya tampilan: `Chips.tsx`. Belum diperiksa di browser. Dokumen: frontend.md.

### 2026-12-16 — Tombol Riwayat dan Tutup shift berdampingan di HP (Selesai)
- Di layar Kasir (< 640px), Riwayat dan Tutup shift kini satu baris sendiri di bawah keterangan shift, berdampingan dengan lebar sama. Hanya tampilan: `ShiftControls.tsx`. Belum diperiksa di browser. Dokumen: frontend.md.

### 2026-12-16 — Menu bawah HP bisa digeser (Selesai)
- Admin dengan banyak modul (Kasir, Produk, Pembelian, Retur, Opname, Rusak, Laporan, Pengaturan) membuat menu bawah di HP menumpuk. Bilah kini `overflow-x-auto` dengan item minimal 4,5rem dan item aktif digulir ke tengah saat berpindah halaman. Hanya tampilan: `AppShell.tsx`. Belum diperiksa di browser. Dokumen: frontend.md.

### 2026-12-16 — Tahap 22: Barang rusak/kedaluwarsa (Selesai)
- Fitur baru: kasir melapor barang rusak atau kedaluwarsa (offline pun bisa), admin menyetujui, stok berkurang, dan nilai kerugian masuk laporan. Modul baru `inventory.writeoff` (preset `retail`; **tenant lama perlu dinyalakan lewat konsol platform**), tabel `stock_writeoffs`, `POST /api/sync/writeoffs`, `GET/POST /api/writeoffs`, `POST /api/writeoffs/{id}/approve|reject`, `stock_movements.reason = writeoff`, Dexie version 3 (`writeoffQueue`), halaman `/rusak`, kolom/kartu di laporan stok dan penjualan, tiga tindakan log aktivitas.
- Keputusan pengguna: kasir lapor lalu admin setuju; kerugian di laporan penjualan dan stok; retur ke supplier tetap terpisah.
- Dokumen diubah: api.md, data-model.md, offline-sync.md, frontend.md, security.md, architecture.md, roadmap.md, README.md.

### 2026-12-15 — Ringkasan retur supplier di laporan stok (Selesai)
- `GET /api/reports/stock` mendapat blok `supplier_returns` (jumlah retur, barang, nilai, dan rincian per penyelesaian pada rentang). Tab Stok, cetak, dan CSV menampilkannya. Tanpa tabel baru. Dokumen: api.md, frontend.md.

### 2026-12-15 — Tahap 21: Retur ke supplier (Selesai)
- Fitur baru: mengembalikan barang dari toko ke supplier. Dua tabel baru (`supplier_returns`, `supplier_return_items`), `GET/POST /api/supplier-returns` dan `GET /api/supplier-returns/{id}`, `stock_movements.reason = supplier_return`, `supplier_return_qty` pada laporan stok, tindakan log `supplier_return.create`, dan tab **Retur** di halaman Pembelian. Memakai modul `purchasing` (tenant tidak perlu mengaktifkan apa pun).
- Keputusan pengguna: langsung selesai tanpa draf; bebas per supplier (tanpa keterkaitan PO); mencatat jenis penyelesaian dan nilai sebagai catatan, tanpa pelacakan utang. Harga diambil server dari harga beli produk; jumlah dibatasi stok.
- Dokumen diubah: api.md, data-model.md, frontend.md, security.md, offline-sync.md, roadmap.md, README.md.
- Dampak: `AutoMigrate` menambah dua tabel saat server start; tanpa migrasi data. Stok produk berkurang saat retur disimpan; laporan stok bertambah satu kolom.

### 2026-12-14 — Meta SEO memakai domain utama (Selesai)
- `canonical`, Open Graph, dan Twitter card di `frontend/index.html` kembali ke `https://kasirgesit.com/` (tidak lagi `app.`), karena aplikasi dilayani lewat beberapa subdomain. Hanya memengaruhi pratinjau tautan dan mesin pencari; tanpa perubahan kode. Dokumen: frontend.md. Bangun ulang image agar berlaku.

### 2026-12-13 — Perbaikan nginx: limit_req_status duplikat (Selesai)
- Di server dengan konfigurasi nginx lain, `limit_req_status 429;` di tingkat `http` (berkas `conf.d` dimuat di `http`) bentrok dengan direktif yang sudah ada: `[emerg] "limit_req_status" directive is duplicate`. Dipindah ke dalam blok `server` di `deploy/nginx.conf` (bersama komentar `limit_req_dry_run`), sehingga tidak bentrok dan nilai 429 berlaku hanya untuk situs ini. Direproduksi dan diverifikasi dengan `nginx -t` di Docker. Pasang ulang berkasnya di server lalu `nginx -t`.

### 2026-12-13 — Domain produksi app.kasirgesit.com (Selesai)
- Aplikasi dilayani di `app.kasirgesit.com`. Diubah: `DOMAIN` contoh di `.env.example`, `server_name` dan petunjuk certbot di `deploy/nginx.conf`, `canonical`/Open Graph/Twitter di `frontend/index.html`. Dokumen: deployment.md, frontend.md. Tanpa perubahan kode aplikasi.
- Dampak: bangun ulang image agar `index.html` baru ikut tertanam. DNS: rekam `A`/`AAAA` (atau CNAME) untuk `app` mengarah ke server; sertifikat certbot untuk `app.kasirgesit.com`.

### 2026-12-13 — Tahap 19c: Dukungan Cloudflare (Selesai)
- Rencana memakai Cloudflare di depan nginx. Tanpa penanganan, `$remote_addr` adalah IP Cloudflare sehingga `limit_req` dan pembatas login per IP menganggap semua pengguna satu IP. Skrip baru `scripts/cloudflare-realip.sh` menulis `/etc/nginx/conf.d/cloudflare-realip.conf` (`set_real_ip_from` untuk rentang resmi Cloudflare, `real_ip_header CF-Connecting-IP`); `deploy/nginx.conf` memuat komentar `limit_req_dry_run` untuk pilot. Panduan firewall (hanya rentang Cloudflare), SSL Full (strict), dan Cache Rule bypass untuk `/api/*`, `/sw.js`, `/index.html`, `/manifest.webmanifest`. Tanpa perubahan kode aplikasi.
- Dokumen diubah: deployment.md, security.md, roadmap.md.
- Diuji: sintaks skrip (`bash -n`), pembuatan berkas dan penolakan data tidak valid dengan sumber lokal palsu, `nginx -t` dengan berkas hasil skrip di Docker. **Belum diuji:** Cloudflare dan server nyata (IP asli di `access.log`, firewall, aturan cache).
- Dampak: jalankan skrip dan `nginx -t` sebelum reload; tanpa itu perilaku sama seperti sebelumnya.

### 2026-12-13 — Perbaikan govulncheck: Go 1.27.5 (Selesai)
- `govulncheck` menemukan dua kerentanan di pustaka standar Go 1.27.4 yang dipanggil kode kita: GO-2026-7052 (CPU berlebih di `net/http` HTTP/2 untuk trailer) dan GO-2026-7038 (memori berlebih saat dekode `encoding/json`, dipakai `httpx.Decode`). Keduanya diperbaiki di **Go 1.27.5**. Perubahan: `go 1.27.5` di `go.mod`, `FROM golang:1.27.5-alpine` di Dockerfile. Tanpa perubahan kode, skema, atau API.
- Dokumen diubah: security.md (catatan pemeriksaan kerentanan).
- Diuji: `govulncheck ./...` kini **"No vulnerabilities found"** (termasuk 4 temuan tidak terpanggil yang tadi tampil), `go vet`, `go test -p 1 ./...`, dan `go build` lulus di Go 1.27.5. Image Docker dengan `golang:1.27.5-alpine` belum dibangun di sini.
- Dampak: image produksi harus dibangun ulang (`up -d --build`); mesin pengembang perlu Go 1.27.5 (otomatis diunduh `GOTOOLCHAIN=auto`, atau perbarui Go sistem).

### 2026-12-12 — Tahap 20: Integritas harga, token ber-exp, log sistem (Selesai)
- `cost_price` penjualan kini selalu dari server; harga jual di bawah harga produk dicatat sebagai `sale.price_below` di log aktivitas (transaksi tetap diterima). Token tanpa `exp` ditolak. Log sistem memakai **logrus**: konsol + berkas `LOG_FILE` (Warn ke atas, JSON, dirotasi dengan lumberjack); semua `log.Printf` lama dialihkan dengan tingkat benar. Dependensi baru: `github.com/sirupsen/logrus`, `gopkg.in/natefinch/lumberjack.v2`. Env baru `LOG_FILE`; compose menambah volume `applogs`. Tanpa perubahan skema.
- Dokumen diubah: api.md, security.md, deployment.md, dev-workflow.md, roadmap.md, README.md.
- Diuji: `go vet`, `go test -p 1 ./...` (tes baru: HPP dari server walau klien berbohong, harga di bawah produk diterima dan dicatat satu kali per transaksi atas nama pengirim, duplikat tidak mencatat ulang, harga lebih tinggi tidak dicatat, token tanpa `exp` ditolak, `applog` hanya menulis Warn ke atas dengan izin 0600, level GORM), `tsc`, tes frontend, build, dan server nyata: 21 percobaan login dari IP berbeda menghasilkan peringatan di `LOG_FILE` (JSON) dan konsol. Penyesuaian tes: koneksi database tes kini ditutup tiap tes (sebelumnya melampaui `max_connections` Postgres saat jumlah tes bertambah); produk uji diberi harga modal. Belum diuji: volume `applogs` pada Docker nyata dan rotasi 20 MB.
- Dampak: token lama tanpa `exp` tidak ada (semua token dibuat server dengan `exp`). Pasang ulang image (Dockerfile membuat folder log).

### 2026-12-12 — Tahap 19: Pembatas laju dan pengerasan produksi (Selesai)
- Token bucket per pengguna (kunci `sub` token) untuk semua API terautentikasi, bucket kegagalan per `tenant|username` di login (IP yang pernah berhasil dikecualikan agar akun tidak bisa dikunci orang luar), `limit_req` per IP di nginx sebagai jaring pengaman longgar, `server_tokens off`, logger GORM tanpa nilai parameter, pembersihan berkala peta pembatas login. Env baru `RATE_USER_BURST` dan `RATE_USER_PER_SEC`. Jawaban `429` dari aplikasi memuat `Retry-After`. Tanpa perubahan skema.
- Dokumen diubah: security.md, api.md, deployment.md, dev-workflow.md, roadmap.md, README.md.
- Diuji: `go vet`, `go test -p 1 ./...` (tes baru: token bucket isi ulang/sapuan/nonaktif, `Known`, `LoginGuard`; dua kasir satu IP tidak saling memblokir; penyerang berganti 20 IP memicu `429` + `Retry-After` sementara pemilik dari IP yang dikenal tetap bisa masuk dan akun lain tidak terdampak; konfigurasi env), `go build`, dan `nginx -t` pada konfigurasi baru (di Docker). **Belum diuji:** perilaku `limit_req` di server nyata dan beban banyak kasir di satu wifi.
- Dampak: pasang ulang `deploy/nginx.conf` di server (`nginx -t` lalu reload); batas per pengguna 120 burst dan 20/dtk cukup longgar untuk sinkron normal.

### 2026-12-12 — Tahap 18: Pemangkasan dan ekspor log aktivitas (Selesai)
- Server menghapus otomatis `activity_logs` lebih tua dari 6 bulan (env baru `ACTIVITY_RETENTION_DAYS`, bawaan 183, `0` = tanpa batas; tugas harian, bertahap). Endpoint baru `GET /api/activity-logs/export` (CSV, owner, maks 20.000 baris; unduhan dicatat sebagai `activity.export`); daftar log memuat `retention_days`. Tombol "Unduh CSV" dan keterangan masa simpan di halaman Log aktivitas. Tanpa perubahan skema.
- Keputusan pengguna: otomatis (bukan tombol hapus manual), 6 bulan. Dampak: catatan lebih tua dari 6 bulan hilang pada penjalanan pertama setelah rilis; unduh CSV lebih dulu bila perlu arsip.
- Dokumen diubah: api.md, data-model.md, security.md, frontend.md, dev-workflow.md, deployment.md, roadmap.md, README.md; `docker-compose.prod.yml` dan `.env.example` memuat `ACTIVITY_RETENTION_DAYS`.
- Diuji: `go vet`, `go test -p 1 ./...` (tes baru: pemangkasan bertahap melewati satu batch 5.000 baris dan menyisakan baris yang belum kedaluwarsa, konfigurasi, CSV termasuk BOM/filter/awalan rumus/akses owner saja/isolasi tenant/batas 20.000, `retention_days`), `tsc`, 82 tes frontend, build, dan uji nyata: server start menghapus 3 baris berumur 200 hari dan mempertahankan baris 100 hari (tercatat di log server), unduhan CSV lewat Chrome menghasilkan berkas benar dan tercatat sebagai `activity.export`. Catatan: pemangkasan juga berjalan saat server start; **rilis pertama langsung menghapus catatan lebih tua dari 183 hari** bila ada.

### 2026-12-12 — Tahap 17: Log cetak ulang struk dan login (Selesai)
- Server mencatat `auth.login` (dengan IP) dan `auth.login_locked` (sekali saat kegagalan ke-5; kegagalan biasa tidak dicatat). Cetak ulang struk di perangkat masuk antrean Dexie baru `activityQueue` (**Dexie v2**) dan dikirim lewat endpoint baru `POST /api/sync/activity` (idempoten, kolom baru `activity_logs.client_id`), sebagai langkah terakhir `syncNow()`. Tindakan baru di halaman Log aktivitas: Masuk, Akun terkunci, Cetak ulang struk.
- Dampak: tabel `activity_logs` bertambah satu baris per login. AutoMigrate menambah kolom `client_id`; perangkat memutakhirkan Dexie otomatis.
- Dokumen diubah: api.md, data-model.md, security.md, offline-sync.md, frontend.md, roadmap.md, README.md.
- Diuji: `go vet`, `go test -p 1 ./...` (tes baru: login dan kunci sekali, sync/activity idempoten dan validasi, isolasi tenant; dua tes log lama disesuaikan karena login kini tercatat), `tsc`, 80 tes frontend (3 baru), build, dan Chrome dengan backend nyata (cetak ulang saat offline masuk antrean, terkirim setelah online, log memuat toko dan pelaku benar). Alamat IP lewat proxy dev Vite tampak sebagai `[::1]`/`127.0.0.1`; di produksi mengikuti `TRUSTED_PROXY`. Belum diuji: perangkat yang sudah punya database Dexie v1 dari rilis lama (migrasi v1 ke v2 hanya menambah tabel).

### 2026-12-12 — Tahap 16: Pencabutan sesi (Selesai)
- Kolom baru `users.token_version`; token memuat `tv`; token dengan versi berbeda atau milik pengguna nonaktif ditolak `401`. Versi naik saat ganti sandi sendiri, `POST /api/auth/logout-all` (baru), dan perubahan sandi/peran/status/akses oleh owner. **Perubahan kontrak:** `POST /api/auth/change-password` kini menjawab `200 {token}` (bukan `204`); klien wajib menyimpan token baru.
- Dampak: pengguna nonaktif kini langsung kehilangan akses (sebelumnya sampai token kedaluwarsa). Token lama tanpa `tv` tetap berlaku sampai versi pengguna naik. Log aktivitas menambah tindakan `auth.logout_all`.
- Dokumen diubah: api.md, data-model.md, security.md, offline-sync.md, frontend.md, roadmap.md, README.md.
- Diuji: `go vet`, `go test -p 1 ./...` (tes baru: sesi, `TenantGuard` per pengguna, cache dikosongkan saat dicabut; tes lama disesuaikan ke respons `200` dan guard memakai pengguna nyata), `tsc`, 77 tes frontend, build, dan Chrome dengan dua perangkat terpisah (ganti sandi di A mengeluarkan B, A tetap masuk termasuk setelah muat ulang, B masuk dengan sandi baru, `logout-all` dengan dialog konfirmasi). Catatan: guard kini menolak subjek token yang bukan UUID pengguna nyata.

### 2026-12-12 — Tahap 15: Log aktivitas (Selesai)
- Tabel baru `activity_logs`; server mencatat tindakan sensitif (produk termasuk perubahan harga/stok, impor, barang masuk, PO, opname, retur, pengguna, toko, ganti sandi) dengan pelaku dari token. Endpoint baru `GET /api/activity-logs` (owner). Halaman `/aktivitas` untuk owner. Pencatatan best-effort.
- Keputusan: cetak ulang struk, login, dan pencabutan token tidak termasuk (ditunda). Fitur inti, bukan modul. Tenant lama tidak perlu mengaktifkan apa pun.
- Dokumen diubah: api.md, data-model.md, security.md, frontend.md, roadmap.md, README.md.
- Diuji: `go vet`, `go test -p 1 ./...` (4 tes baru: pencatatan dan pembacaan, akses dan isolasi tenant, barang masuk dan impor, opname/retur/PO), `tsc`, 77 tes frontend (4 baru), build, dan Chrome dengan backend nyata (isi log, filter tindakan/toko/tanggal, 390px, tema gelap). Koreksi saat uji: tindakan tingkat usaha (pengguna, toko, sandi) awalnya tercatat dengan `store_id` toko aktif; kini `0` sesuai rancangan.

### 2026-12-12 — Tahap 14: Kategori rapi (Selesai)
- Server merapikan `category` produk saat tambah, ubah, dan impor: spasi dibuang/diseragamkan dan ejaan mengikuti kategori yang sudah ada di toko (tak peka huruf besar/kecil). Tanpa perubahan skema; kategori lama tidak diubah otomatis. Keputusan: tabel kategori penuh tidak dikerjakan (butuh migrasi dan layar baru).
- Dokumen diubah: api.md, data-model.md, roadmap.md, README.md.
- Hanya backend (`cleanCategory`, `canonicalCategory` di `handlers/product.go`, dipakai juga oleh impor). Frontend tidak berubah: form produk sudah menyimpan respons server dan menyarankan kategori yang ada. Diuji: `go vet`, `go test -p 1 ./...` (3 tes baru: pembersihan, ejaan mengikuti yang ada, impor diseragamkan).

### 2026-12-12 — Tahap 13: Keranjang tahan mati lampu (Selesai)
- Keranjang kasir yang berjalan disimpan otomatis ke `meta` (`cart.active`) dan dipulihkan saat layar Kasir dibuka; dihapus atomik bersama penyimpanan penjualan; kedaluwarsa 24 jam. Hanya frontend; tanpa perubahan API atau skema.
- Dokumen diubah: offline-sync.md, frontend.md, roadmap.md, README.md.
- Diuji: `tsc`, 73 tes frontend (2 baru: serialisasi dan penolakan data rusak/kedaluwarsa), build, dan Chrome dengan backend nyata (keranjang pulih setelah muat ulang dengan total benar; setelah bayar, IndexedDB berisi 1 penjualan dan tanpa `cart.active`). Belum diuji: mematikan daya sungguhan; kedaluwarsa 24 jam hanya lewat tes unit.

### 2026-12-12 — Tahap 12: Ganti sandi mandiri (Selesai)
- Endpoint baru `POST /api/auth/change-password` (semua peran, wajib sandi lama, dibatasi pembatas login, aturan panjang sama dengan halaman Pengguna). Kartu "Ganti sandi" di Pengaturan; hash login offline di perangkat ikut diperbarui. Tanpa perubahan skema. Token lama tidak dicabut (risiko dicatat di security.md).
- Dokumen diubah: api.md, security.md, offline-sync.md, frontend.md, roadmap.md, README.md.
- Diuji: `go vet`, `go test -p 1 ./...` (4 tes baru: alur, validasi, PIN kasir, pembatas), `tsc`, 71 tes frontend, build, dan 9 pemeriksaan Chrome dengan backend nyata (validasi, sandi lama salah, berhasil, login offline memakai sandi baru, kartu nonaktif saat offline). Hasil akhir sama dengan rencana; kasir melihat judul "Ganti PIN".

### 2026-12-11 — Tahap 11: Retur penjualan (Selesai)
- Modul baru `sales.returns` (per toko, online saja, admin/owner): retur **per barang** dari struk yang sudah di server, boleh sebagian dan berkali-kali; struk asal tidak diubah. Nilai retur dihitung server (diskon transaksi dibagi sebanding, total retur semua barang = total struk persis). Uang kembali mengikuti metode bayar asal; retur tunai dibebankan ke shift terbuka yang dipilih. Tiap baris ditandai **masuk stok** (stok bertambah, `stock_movements` `reason = return`, harga pokok kembali) atau **rusak** (stok tidak berubah). `id` retur dibuat klien (idempoten).
- Endpoint baru: `GET /api/sales`, `GET /api/sales/{id}`, `POST /api/sales/{id}/returns`, `GET /api/returns`, `GET /api/returns/{id}`, `GET /api/shifts/open`. Tabel baru: `sale_returns`, `sale_return_items`. Laporan harian menambah `returns_count`, `returns_total`, `returns_cost`, `net_total`, `net_profit`, `returns_by_payment`, `daily[].returns_total`, `shifts[].cash_refunds`; `shifts[].difference` kini memperhitungkan retur tunai. Laporan stok menambah `return_qty`. Halaman baru `/retur`.
- Keputusan: retur oleh kasir/offline dan penukaran barang ditunda. Tenant yang sudah ada harus menyalakan modul di konsol platform. Dokumen diubah: api.md, data-model.md, offline-sync.md, frontend.md, security.md, architecture.md, roadmap.md, README.md.
- 11a backend dan 11b frontend **Selesai**. Diuji: `go vet`, `go test -p 1 ./...` (8 tes retur baru), `tsc`, 67 tes frontend, build, dan 29 pemeriksaan di Chrome dengan backend nyata (termasuk 390px dan tema gelap). Hasil akhir sama dengan rencana; bar bawah HP kini 7 item untuk admin dengan semua modul (tiap item ≥ 44px). Belum diuji: cetak bukti retur di printer sungguhan (hanya isi dan pemanggilan `window.print()`), tabel daftar retur di HP perlu digeser horizontal (sesuai desain).

### 2026-12-11 — Masa berlaku token login 8 jam (Selesai)
- `tokenTTL` di `handlers/auth.go` turun dari 12 jam ke 8 jam agar sesuai satu shift; berlaku untuk token tenant dan token konsol platform. Tidak ada perubahan API atau skema. Dampak: pengguna yang masuk lebih dari 8 jam lalu harus login ulang (online); token yang sudah terbit tetap berlaku sampai habis menurut masa berlakunya sendiri. Dokumen diubah: security.md, offline-sync.md.

### 2026-12-11 — Tahap 10: Stok opname (Selesai)
- Modul baru `inventory.opname` (per toko, online saja, admin/owner): sesi opname dengan status `draft` → `completed`/`cancelled`, nomor `OP-YYYYMMDD-NNNN`, satu draf per toko, boleh sebagian. Saat selesai, stok disesuaikan `stock + (counted − system)` dan dicatat di `stock_movements` (`reason = adjustment`, `ref_id` = opname). `system_qty` adalah snapshot stok saat produk dihitung. Laporan stok mendapat `adjustment_qty`.
- Endpoint baru: `/api/stock-opnames` (daftar, buat), `/{id}`, `/{id}/items` (PUT, DELETE per produk), `/{id}/complete`, `/{id}/cancel`. Tabel baru: `stock_opnames`, `stock_opname_items`. Halaman baru `/opname` dengan peringatan transaksi belum terkirim dan cetak lembar hitung.
- Keputusan: transaksi offline ditangani dengan peringatan (bukan penguncian stok); risiko stok tercatat dua kali diterima dan dijelaskan di offline-sync.md. Tenant yang sudah ada harus menyalakan modul di konsol platform. Dokumen diubah: api.md, data-model.md, offline-sync.md, frontend.md, security.md, architecture.md, roadmap.md, README.md.
- 10a backend **Selesai**: model `StockOpname`/`StockOpnameItem`, `handlers/opname.go`, kunci fitur dan preset retail, `adjustment_qty` di laporan stok. Satu draf per toko ditegakkan dengan mengunci baris toko di dalam transaksi `POST`. Diuji: `go vet`, `go test -p 1 ./...` (9 tes opname baru), `go build`. 10b frontend **Selesai**: halaman `/opname` (daftar sesi), `OpnameSheet` (scan/cari, simpan per baris, selesaikan, batalkan, cetak lembar hitung per kategori), peringatan transaksi belum terkirim, kolom Penyesuaian di laporan stok. Diuji: `tsc`, 62 tes frontend, build, `oxlint` (hanya peringatan pola lama), dan 38 pemeriksaan di Chrome dengan backend nyata, termasuk 390px dan tema gelap. Hasil akhir berbeda dari rencana: menu bernama "Opname" (bukan "Stok opname") agar muat di bar bawah; kolom jumlah fisik memilih seluruh isi saat difokus; saat offline sheet yang terbuka tetap tampil (halaman daftar tidak lagi menggantikannya); di HP kolom Stok sistem dan Nilai disembunyikan. Belum diuji: cetak lembar hitung di printer sungguhan (hanya isi dan pemanggilan `window.print()`).

### 2026-12-11 — Tahap 9: Pintasan selesaikan pembayaran dan cetak struk (Selesai)
- Dialog Bayar: `Enter`/`F9` selesaikan, `F10` selesaikan + cetak struk, kotak centang "Cetak struk otomatis" (`kg.autoprint`); layar sukses: `Enter` transaksi baru, `P`/`F8` cetak. Hanya frontend (`PaymentDialog.tsx`); tidak ada perubahan API/skema. Dokumen: frontend.md, offline-sync.md. Diuji di Chrome (9 skenario: Enter, F9, F10, P, cetak otomatis, uang kurang ditolak), `tsc`, 56 tes. Cetak otomatis memakai sakelar (Switch) karena komponen Checkbox belum ada; baris petunjuk tombol tampil di layar md ke atas.

### 2026-12-11 — Perbaikan tata letak form PO (Selesai)
- Setelah tanggal perkiraan tiba dipilih, tombol Kosongkan (X) membuat kolom tanggal melebar sehingga menimpa kotak Catatan (desktop) atau terpotong (HP). Kolom kini `min-w-0` dan tombol X `shrink-0`. Isi catatan tidak pernah berubah. Hanya tampilan: `PurchaseOrderForm.tsx`.

### 2026-12-11 — Tahap 8: Supplier dan PO (Selesai)
- Modul baru `purchasing` (per toko, online saja): supplier (CRUD, soft delete), pesanan pembelian dengan status `draft` → `ordered` → `partial` → `received` (atau `cancelled`), penerimaan bertahap yang menambah stok, mengganti harga beli, dan mencatat `stock_movements` (`reason = restock`, `ref_id` = PO). Nomor PO `PO-YYYYMMDD-NNNN`.
- Endpoint baru: `/api/suppliers`, `/api/purchase-orders` dan aksi `order`, `receive`, `close`, `cancel`. Tabel baru: `suppliers`, `purchase_orders`, `purchase_order_items`. Halaman baru `/pembelian` (tab Pesanan dan Supplier) dengan cetak PO.
- Keputusan: harga beli produk mengikuti harga di PO saat diterima; supplier tidak boleh dihapus bila masih punya PO terbuka; hutang/pembayaran supplier ditunda. Tenant yang sudah ada harus menyalakan modul di konsol platform. Dokumen diubah: api.md, data-model.md, frontend.md, security.md, offline-sync.md, architecture.md, roadmap.md, README.md.
- Diuji: 7 tes Go baru (aturan supplier, alur terima + stok + harga beli, tutup/batal/daftar, validasi, isolasi tenant dan fitur mati, 6 penerimaan serentak hanya satu berhasil, produk terhapus tetap bisa diterima), `go vet`, `go test -p 1 ./...`, `tsc`, 56 tes frontend, build, dan skenario Chrome (supplier, buat PO, pesan, terima sebagian dan penuh, cetak) di 1280 dan 390px tanpa geser horizontal. Hasil akhir berbeda dari rencana: pencarian produk di form PO memakai data lokal Dexie; `Chips` membungkus baris bila opsi lebih dari 3; sheet penuh lebar di HP. Belum diuji: tema gelap halaman baru.

### 2026-12-11 — Selaraskan dokumen dengan rilis tahap 7 (Selesai)
- Hasil pengecekan setelah commit multi-tenant: kode sehat (`go vet`, `go test -p 1 ./...`, `tsc`, 48 tes frontend, build lulus). Dokumen yang tertinggal diperbaiki: deployment.md (masih menyebut `ADMIN_*`/`STORE_NAME`, login admin, dan "Direncanakan"), README.md (tabel API tanpa owner/laporan, konsol platform "menyusul"), frontend.md (tabel rute `/toko`, `/pengguna`, `/platform` masih "Direncanakan" dan path file salah). Hanya dokumen.

### 2026-12-10 — Tahap 7b, 7d, 7e: pengelolaan toko dan pengguna, halaman owner, konsol platform (Selesai)
- 7b: `GET/POST/PUT /api/stores` (owner), `store_ids` pada `/api/users`, batas `max_stores`/`max_users` ditegakkan (`409`), `PlatformAuth` dan `POST /api/platform/auth/login`. 7e: `/api/platform/*` (katalog fitur, tenant, status, batas, modul). 7d dan 7e juga memuat UI: halaman `/toko` dan `/pengguna` (owner), konsol `/platform`.
- Diuji: `go test -p 1 ./...` (CRUD dan batas toko, akses toko dan batas pengguna, pemisahan token platform/tenant, siklus hidup tenant, pembatas login platform), `tsc`, 48 tes frontend, build, dan 34 skenario Chrome (buat usaha di konsol, halaman Toko dan Pengguna, batas, kasir hanya toko yang diizinkan, matikan modul, tangguhkan dan aktifkan kembali) dengan tangkapan layar 1280 dan 390px. Hasil akhir berbeda dari rencana: halaman Toko dan Pengguna dibuka dari kartu "Kelola usaha" di Pengaturan (bukan menu utama), dan `GET /api/stores` hanya untuk owner. Belum diuji: tema gelap halaman baru.
- Dampak ke tim: tidak ada perubahan skema. Setelah 7e, tenant dibuat lewat konsol (`cmd/seed-tenant` tetap ada untuk dev).

### 2026-12-10 — Tahap 7c: frontend perangkat multi-tenant (Selesai)
- Login dengan kode usaha; database Dexie dipisah per toko (`kasirgesit-<kodeusaha>-<storeId>`) ditambah database perangkat untuk kredensial; kode perangkat pindah ke `localStorage` (`kg.device`); pemilih toko di header dengan peringatan transaksi belum terkirim; peran `owner` diperlakukan seperti admin di UI; menu, rute, tab Laporan, tombol Barang masuk dan Impor mengikuti fitur tenant (`lib/features.ts`).
- Backend: `POST /api/auth/switch-store` (rencana 7b) ikut dikerjakan karena pemilih toko membutuhkannya (tes: pindah toko, toko tenant lain 404, toko nonaktif 403, kasir hanya toko yang diizinkan, tenant ditangguhkan 403).
- Hasil akhir berbeda dari rencana: tombol pemilih toko berbentuk Popover (bukan Select), dan di HP kontrol header turun ke baris kedua untuk pengguna multi-toko. Aplikasi web bisa masuk lagi ke backend tahap 7.
- Dampak ke tim: data lokal lama (database `kasirgesit`) tidak dimigrasi dan tidak dipakai lagi. Dokumen diubah: offline-sync.md, api.md, roadmap.md.

### 2026-12-10 — Perintah seed tenant untuk pengembangan (Selesai)
- `backend/cmd/seed-tenant`: membuat satu tenant, toko, dan owner pada database dev lewat `tenancy.CreateTenant` (idempoten, menolak host database non-lokal tanpa `-force`). Hanya alat pengembangan; tidak ada perubahan API atau skema. `pgx/v5` kini dependensi langsung (dipakai membaca host dari `DB_DSN`). Dokumen diubah: dev-workflow.md, roadmap.md, README.md.

### 2026-12-10 — Hapus migrasi data lama dan LEGACY_TENANT_CODE (Selesai)
- Belum ada data produksi, jadi langkah `tenancy_v1`, tabel `schema_versions`, runner migrasi, dan env `LEGACY_TENANT_CODE` dihapus; rencana migrasi data lokal perangkat lama (Dexie) dibatalkan. Database dibuat ulang saat rilis tahap 7. Dokumen diubah: data-model.md, offline-sync.md, deployment.md, dev-workflow.md, roadmap.md, README.md.
- Dampak ke tim: database dev lama (skema satu-toko) harus dibuang: `docker compose down -v && docker compose up -d db`.

### 2026-12-10 — Tahap 7: SaaS multi-tenant dan modul per jenis usaha (Berjalan; 7a Selesai)
- Rancangan: tenant (usaha) → banyak toko; peran baru `owner`; login dengan kode usaha; satu database dengan `tenant_id` hanya di tabel tingkat tenant (data operasional tetap `store_id`); `TenantGuard` dan token `tid`/`aud`; modul/fitur per tenant dengan katalog di kode (`internal/features`, `lib/features.ts`), preset per jenis usaha (hanya `retail` sekarang), `RequireFeature` di server dan penyembunyian menu di klien; Dexie dipisah per toko dengan migrasi perangkat lama; konsol platform `/platform` untuk membuat tenant, mengatur batas, status, dan modul.
- Tabel baru: `tenants`, `user_stores`, `tenant_features`, `platform_users`. Kolom baru: `stores.tenant_id`, `stores.active`, `users.tenant_id`; `users.store_id` **dihapus**.
- Endpoint baru: `POST /api/auth/switch-store`, `/api/stores`, `/api/platform/*`. Berubah: `POST /api/auth/login` (wajib `tenant_code`, response memuat `tenant`, `stores`, `features`), `GET /api/me`, `/api/users` (owner, `store_ids`), endpoint restock/import/laporan mendapat pemeriksaan fitur.
- Dampak ke tim: **tanpa migrasi data** (belum ada data produksi): database dibuat ulang (dev: `docker compose down -v`). Env baru `PLATFORM_ADMIN_USERNAME`, `PLATFORM_ADMIN_PASSWORD`; `ADMIN_*` dan `STORE_NAME` dihapus. Pengguna masuk dengan kode usaha; tenant pertama dibuat lewat konsol platform (7e).
- Kode per sub-tahap 7a-7e. **7a (Selesai):** paket `features`, `tenancy`, `testutil`; model tenant; `TenantGuard`, `RequireFeature`, klaim `tid`/`aud`; login dengan `tenant_code`; peran `owner`; env `PLATFORM_ADMIN_*` menggantikan `ADMIN_*` dan `STORE_NAME` (termasuk `docker-compose.prod.yml` dan `.env.example`). Bug yang ditemukan tes: GORM mengganti nilai 0 dengan default kolom saat insert, sehingga batas tenant "0 = tanpa batas" menjadi 1 dan 5; diperbaiki lewat `tenancy.SetLimits`. **Frontend belum kompatibel dengan backend 7a** (login belum mengirim kode usaha) sampai 7c. Tes DB kini wajib `go test -p 1`. 7a juga memuat login `tenant_code`, klaim token baru, `/api/me` baru, dan `/api/users` minimal per tenant (lihat roadmap.md). Dokumen diubah: architecture.md, data-model.md, api.md, security.md, offline-sync.md, frontend.md, deployment.md, roadmap.md, README.md, ../../CLAUDE.md.

### 2026-12-10 — Meta SEO di index.html (Selesai)
- Judul, meta description (berisi slogan dan kata kunci), canonical, Open Graph, dan Twitter card di `frontend/index.html`. Hanya frontend; tidak ada perubahan API. Dokumen diubah: frontend.md.

### 2026-12-10 — Slogan "Kasirnya gesit, tokonya laris" (Selesai)
- Slogan tampil di halaman Login di bawah logo, serta di meta description dan description manifest PWA. Satu konstanta (`lib/brand.ts`). Hanya frontend; tidak ada perubahan API. Dokumen diubah: frontend.md.

### 2026-12-10 — Roadmap: daftar verifikasi dan prioritas fitur ditunda (Selesai)
- roadmap.md: bagian **Sebelum dipakai di toko** (daftar centang uji lapangan yang belum dilakukan) dan **Ditunda** menjadi tabel berprioritas dengan alasan dan dampak. Hanya dokumen; tidak ada perubahan kode. Dokumen diubah: roadmap.md.

### 2026-12-10 — Rapikan menu Laporan di HP (Selesai)
- Header Laporan di layar < 640px ditata ulang (chip, pintasan, Dari/Sampai, Muat, Cetak/Unduh berbentuk kolom rapi, tanpa geser horizontal); `DatePicker` menampilkan tanggal singkat di HP. Hanya frontend. Dokumen diubah: frontend.md.

### 2026-12-10 — Laporan stok, tahap 5e (Selesai)
- Endpoint baru `GET /api/reports/stock` (admin): stok saat ini, nilai persediaan, status Habis/Menipis/Aman, serta jumlah terjual dan barang masuk pada rentang tanggal.
- Halaman Laporan mendapat tab **Stok** dengan filter status, pencarian, cetak/PDF, dan unduh Excel (CSV). Tidak ada perubahan skema.
- Dokumen diubah: api.md, frontend.md, roadmap.md, README.md.

### 2026-12-10 — Laporan per rentang tanggal: cetak/PDF dan Excel, tahap 5d (Selesai)
- `GET /api/reports/daily` menerima `from`/`to` (maks 366 hari) dan mengembalikan `daily` (rincian per hari). `date=` tetap berlaku.
- Halaman Laporan: pemilih Dari/Sampai, tombol Cetak / simpan PDF (tata letak A4) dan Unduh Excel (CSV `;`, UTF-8 BOM).
- Keputusan: tanpa pustaka PDF/xlsx (cetak lewat dialog browser, Excel lewat CSV) agar bundel kecil dan tetap bekerja di PWA. Dokumen diubah: api.md, frontend.md.

### 2026-12-10 — Pemilih tanggal Laporan memakai Calendar shadcn (Selesai)
- Kolom tanggal bawaan browser (`<input type="date">`) diganti komponen `DatePicker` (Popover + Calendar shadcn, bahasa Indonesia, minggu mulai Senin, tanggal masa depan dinonaktifkan). Hanya frontend; tidak ada perubahan API.
- Dependensi baru: `react-day-picker` dan `date-fns` (dibawa komponen Calendar shadcn).
- Dokumen diubah: frontend.md.

### 2026-12-10 — Riwayat transaksi dan cetak ulang struk, tahap 5c (Selesai)
- Panel **Riwayat** di layar Kasir (transaksi perangkat ini; cari nomor struk; Hari ini/Semua; maks 100 terbaru) dengan tombol **Cetak ulang**; salinan diberi "*** CETAK ULANG ***" dan waktu cetak ulang. Isi struk dari transaksi tersimpan.
- Keputusan: semua staf boleh cetak ulang, tanpa log audit (risiko dicatat di security.md); hanya data lokal, riwayat lintas perangkat ditunda; tidak ada perubahan API/skema.
- Dokumen diubah: frontend.md, offline-sync.md, security.md, roadmap.md, README.md.
- Diuji: 4 tes unit baru (`lib/history.ts`: batas hari 00:00/23:59, cari nomor struk, gabungan); E2E Chrome 11 pemeriksaan: riwayat kosong, struk asli tanpa penanda, daftar terbaru-dulu dengan status "Belum terkirim", cetak ulang **saat offline** (penanda, waktu, nomor struk, item, total, kasir, nama toko), cari dan filter, status berubah "Terkirim" setelah online, cetak ulang tidak menambah transaksi, HP 390px tanpa scroll horizontal. `window.print` ditangkap di uji (isi struk diperiksa, bukan hasil cetak fisik).
- Belum diuji: printer thermal sungguhan (tata letak salinan di 58/80mm); penanda "CETAK ULANG" menambah 2 baris, jadi cek panjang kertas.

### 2026-12-10 — Folder Logo-KasirGesit tidak di-git (Selesai)
- Atas permintaan: `Logo-KasirGesit/` masuk `.gitignore`. Aset yang dipakai aplikasi sudah disalin ke `frontend/public/` dan `frontend/src/assets/logo/` sehingga build (termasuk `Dockerfile`, yang sudah mengabaikannya lewat `.dockerignore`) tidak terpengaruh.
- Dokumen diubah: frontend.md (bagian Logo dan ikon).

### 2026-12-10 — nginx.conf hanya HTTP, HTTPS oleh certbot (Selesai)
- Atas permintaan: `deploy/nginx.conf` kini hanya satu blok `server` port 80 (proxy ke `127.0.0.1:8080`, gzip, batas body, `X-Forwarded-For` ditimpa). Blok 443, jalur sertifikat, HSTS, dan jalur ACME dihapus; `certbot --nginx` yang menulisnya.
- Dokumen diubah: deployment.md (bagian nginx dan HTTPS, catatan keamanan), security.md, architecture.md, roadmap.md.
- Diuji: `nginx -t` dan proxy HTTP (health, SPA, `/api/*` 404, header aplikasi, pembatas login dengan XFF palsu) pada container nginx uji. Belum diuji: certbot sungguhan di server.

### 2026-12-10 — Proxy produksi diganti nginx (Selesai)
- Atas permintaan: tanpa Caddy. `deploy/Caddyfile` dihapus; `deploy/nginx.conf` ditambah (hanya berkas konfigurasi; nginx dipasang dan dikelola di server, bukan di compose). Service `caddy` dihapus dari `docker-compose.prod.yml`; `app` kini dipublikasikan **hanya** di `127.0.0.1:${APP_PORT:-8080}`.
- Dokumen diubah: deployment.md, architecture.md, security.md, roadmap.md, README.md, .env.example, changelog.md (catatan tahap 6 di bawah yang menyebut Caddy kini usang).
- Diuji: `docker compose config` valid; `nginx -t` sukses; nginx (container uji, port dan sertifikat sementara) di depan `app`: health lewat HTTPS 200, HTTP dialihkan 301, header (HSTS, CSP, X-Frame-Options), fallback SPA, `/api/*` JSON 404, dan pembatas login tetap memblokir percobaan ke-6 walau tiap permintaan memalsukan `X-Forwarded-For` berbeda (karena nginx menimpa header itu). Temuan: `text/javascript` ditambahkan ke `gzip_types` (Go mengirim tipe itu untuk JS).
- Belum diuji: nginx sungguhan di server Anda dengan sertifikat Let's Encrypt, dan perpanjangan sertifikat.

### 2026-12-10 — Rilis produksi, tahap 6 (Selesai)
- Satu binary Go menyajikan frontend (`internal/web`, `go:embed`) dengan cache PWA yang benar dan header keamanan; `Dockerfile` bertahap; `docker-compose.prod.yml` (app + Postgres; HTTPS lewat nginx buatan Anda dengan `deploy/nginx.conf`); `scripts/backup.sh`; dokumen baru deployment.md.
- Perubahan perilaku: `GET /api/health` kini memeriksa database (503 bila gagal); `/api/*` tak dikenal menjawab JSON 404; env baru `TRUSTED_PROXY` (pembatas login memakai `X-Forwarded-For` bila `true`).
- Dokumen diubah: deployment.md (baru), README.md, roadmap.md, architecture.md, security.md, api.md, dev-workflow.md.
- Diuji: 12 tes Go baru (penyaji SPA: cache, fallback, 404 berekstensi, path traversal, tanpa frontend; `clientIP` dengan/ tanpa proxy tepercaya; header keamanan); stack penuh `docker compose` (db + app + caddy) dibangun dan dijalankan lokal: health 200 lewat HTTPS, redirect HTTP→HTTPS, header (CSP, HSTS, nosniff, DENY), gzip, `assets/*` immutable, `sw.js`/index no-cache, deep link SPA, `/api/*` tak dikenal JSON 404, login, db tidak membuka port; Chrome: login, buka shift, jual, transaksi sampai ke server, muat ulang saat offline tetap membuka aplikasi (service worker), tanpa galat konsol atau pelanggaran CSP; backup → hapus data → pulihkan → data kembali, retensi menghapus berkas lama.
- Belum diuji: penerbitan sertifikat Let's Encrypt sungguhan (butuh domain publik), jadwal cron backup, rilis ulang pada data yang sudah berisi dengan perubahan skema.
- Catatan: image dasar (`node:24-alpine`, `golang:1.27-alpine`, `alpine:3.22`, `caddy:2-alpine`, `postgres:17-alpine`) memakai tag mengambang; kunci versi bila ingin build yang bisa diulang persis.


### 2026-12-10 — Logo dan favicon resmi (Selesai)
- Memakai aset dari `Logo-KasirGesit/`: favicon (ico/svg/png), apple-touch-icon, ikon PWA (any + maskable) menggantikan ikon sementara; logo di navigasi samping dan halaman Login (komponen `Logo.tsx`).
- Dokumen diubah: frontend.md (bagian PWA dan Logo dan ikon).
- Nama tampil diseragamkan menjadi "KasirGesit" (judul tab dan manifes PWA).
- Diuji: manifes memuat 4 ikon (2 `any`, 2 `maskable`), semua berkas favicon/ikon terlayani (200), halaman Login menampilkan logo di tema terang dan gelap tanpa 404. Belum diuji: pemasangan PWA di HP sungguhan (tampilan ikon maskable).

### 2026-12-10 — Barang masuk dan impor CSV, tahap 5b (Selesai)
- `POST /api/products/{id}/restock` (tambah stok + kartu stok `restock` + harga beli opsional) dan `POST /api/products/import` (upsert menurut barcode, semua-atau-tidak-sama-sekali, stok produk yang sudah ada tidak ditimpa); kolom `stock_movements.note`; dialog Barang masuk dan Impor CSV di halaman Produk.
- Keputusan: hanya admin dan online (tanpa antrean offline); format CSV saja, `.xlsx` ditunda (butuh pustaka); desimal pada harga ditolak, tidak dibulatkan; pemisah `,` atau `;` terdeteksi otomatis.
- Dokumen diubah: roadmap.md, data-model.md, api.md, offline-sync.md, frontend.md, security.md.
- Perubahan kecil: `ApiError` di klien kini membawa `rows` (rincian galat per baris dari server).
- Diuji: 6 fungsi tes Go baru di Postgres 17 sekali pakai (barang masuk: stok, kartu stok, harga beli, memulihkan stok minus, 422/404/403, isolasi toko; impor: tambah+perbarui tanpa menimpa stok, impor ulang aman, semua-atau-tidak-sama-sekali dengan galat per baris, batas, kasir 403, isolasi toko, produk terhapus); 11 tes unit parser CSV; E2E Chrome 14 pemeriksaan (barang masuk lewat UI dan stok lokal ikut, impor dengan galat lalu valid memakai pemisah `;`, BOM, kutip, `Rp`, HP 390px tanpa scroll horizontal, tombol nonaktif offline, kasir tanpa tombol).
- Belum diuji: berkas CSV ribuan baris asli dari Excel, dan `.xlsx` memang belum didukung.

### 2026-12-10 — Shift kasir dan laporan harian, tahap 5 (Selesai)
- Tabel `shifts`; `POST /api/sync/shifts` (idempoten); `sales.shift_id` kini terisi dan divalidasi; `GET /api/reports/daily` (admin); Dexie v3 (`shifts`); kartu Buka/Tutup shift di layar Kasir; halaman Laporan.
- Keputusan: penjualan wajib dalam shift terbuka (satu per perangkat); shift dikirim sebelum transaksi; shift tertutup tidak bisa diubah; laporan hanya admin dan online; hari laporan di zona Asia/Jakarta; laba kotor = total − Σ(qty × harga modal).
- Barang masuk dan impor CSV dipindah ke tahap 5b agar shift dan laporan bisa dipakai lebih dulu.
- Dokumen diubah: roadmap.md, README.md, data-model.md, api.md, offline-sync.md, frontend.md, security.md.
- Bug yang ditemukan saat uji: kode perangkat sebelumnya baru dibuat pada transaksi pertama, sehingga shift yang dibuka lebih dulu terkirim dengan `device_id` kosong (server menjawab 400). Sekarang dibuat saat pertama dibutuhkan (`db/device.ts`).
- Diuji: 10 fungsi tes Go baru (validasi shift, sinkron shift buka/tutup/ulang, isolasi toko, transaksi dengan shift, laporan: total, laba, batas hari 23:59/00:00 WIB, hari kosong, isolasi toko, 403 kasir, tanggal salah, daftar shift) di Postgres 17 sekali pakai; 4 tes unit frontend (`lib/shift.ts`); E2E Chrome 17 pemeriksaan (buka shift offline, jual, tutup dengan selisih, kirim saat online, laporan di server dan UI, HP 390px tanpa scroll horizontal, kasir tanpa menu Laporan). Belum diuji: dua perangkat dengan shift terbuka bersamaan, laporan dengan data besar.

### 2026-12-10 — Sinkron transaksi tahap 4 (Selesai)
- Tabel `sales`, `sale_items`, `payments`, `stock_movements`; endpoint `POST /api/sync/transactions` (idempoten, validasi ulang aritmetika, stok atomik, boleh minus); worker kirim di klien; status `synced`/`failed`; kartu Sinkronisasi di Pengaturan.
- Keputusan baru: staf mana pun boleh mengirim transaksi kasir lain (perangkat dipakai bergantian), pengirim dicatat di `synced_by`; transaksi `failed` tetap mengurangi stok lokal dan tidak bisa dihapus; urutan wajib kirim lalu tarik.
- Dokumen diubah: api.md, data-model.md, offline-sync.md, security.md, frontend.md, dev-workflow.md, roadmap.md, README.md.
- Tambahan kecil: `vite.config.ts` membaca `API_PROXY` agar dev/preview bisa menunjuk backend di port lain.
- Diuji: 20 tes Go (validasi murni + 15 tes database di Postgres 17 sekali pakai: idempotensi, stok atomik/minus, isolasi toko, tolak/duplikat, urutan hasil) dan E2E Chrome 20 pemeriksaan (jual offline, kirim otomatis saat online, kirim ulang tanpa ganda, ditolak jadi gagal, "Coba kirim lagi"). Belum diuji: beban batch >50 dan dua perangkat bersamaan.
- Dampak ke tim: `AutoMigrate` menambah 4 tabel; tes Go yang butuh database memakai `TEST_DB_DSN` (Postgres sekali pakai, lihat dev-workflow.md).

### 2026-12-10 — Tinggi tombol diseragamkan (Selesai)
- Menyederhanakan tinggi tombol menjadi hanya 40px dan 48px; `sm` dibuat 40px. Tombol dalam satu baris/grup wajib sama tinggi. Layar kasir memakai 48px untuk semua tombol aksi.
- Dokumen diubah: frontend.md (bagian "Aturan tinggi tombol").
- Dampak ke tim: komponen baru wajib mengikuti aturan ini.
- **Bug yang ditemukan:** tombol ikon (`size="icon"`, `icon-lg`) memakai kelas `size-control`/`size-touch` yang belum didefinisikan, sehingga tingginya hanya 22px (tombol sinkron/tema di header dan stepper jumlah lebih kecil dari tombol lain). Sekarang utilitas `size-control` (40px) dan `size-touch` (48px) ada di `index.css`.
- Diperbaiki juga: footer dialog Bayar dan dialog hasil (Batal/Cetak 40px di samping tombol utama 48px), panel keranjang (Tahan pesanan dan Pesanan tertahan 40px di bawah Bayar 48px).
- Diuji: tinggi tombol diukur di Chrome untuk 12 grup (keranjang, header, dialog bayar/hasil, sheet tertahan, pengaturan, produk, HP); semua seragam per grup.

### 2026-12-10 — Backend membaca .env otomatis (Selesai)
- `config.LoadDotEnv` memuat `.env` di direktori kerja saat start (tanpa dependensi baru). Environment yang sudah ada menang atas `.env`. File tidak ada dilewati; format salah menghentikan server dengan pesan baris.
- Dokumen diubah: dev-workflow.md, architecture.md, security.md, README.md, backend/.env.example.
- Dampak ke tim: tidak perlu lagi `set -a; . ./.env; set +a`. Cara lama tetap bekerja. Server harus dijalankan dari folder `backend/` (`.env` dicari di direktori kerja).
- Diuji: 5 tes unit Go (`go test ./internal/config`: parsing, environment menang, file tidak ada, error menyebut nomor baris tanpa membocorkan isi, tersambung ke `config.Load`) dan run nyata dengan environment kosong.

### 2026-12-10 — Layar kasir tahap 3 (Selesai)
- Layar Kasir (katalog, scan barcode, keranjang, diskon, tahan pesanan, bayar tunai/QRIS/transfer, struk cetak), halaman Pengaturan, `PUT /api/store`, badge "N belum terkirim".
- Transaksi disimpan lokal di IndexedDB (Dexie **v2**: `sales`, `heldOrders`); dikirim ke server sejak tahap 4. Stok tampil = stok server − transaksi yang belum diterima server (pending dan failed).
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
