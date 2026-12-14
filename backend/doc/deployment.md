# Deployment produksi

**Status: Selesai (tahap 6).** Cara menjalankan Kasirgesit di server (app.kasirgesit.com) dengan Docker Compose: satu binary Go yang menyajikan frontend, PostgreSQL, dan HTTPS otomatis.

## Susunan

```
Internet ──443/80──► nginx (di server, Anda yang kelola) ──► app (binary Go + frontend tertanam) ──► db (PostgreSQL 17)
                    kompresi, HTTPS (certbot)                127.0.0.1:8080 saja                    volume pgdata
```

| Bagian | Peran | Port |
| --- | --- | --- |
| **nginx** (di luar Docker) | kompresi dan meneruskan ke `app`. Konfigurasi HTTP siap pakai: [deploy/nginx.conf](../../deploy/nginx.conf); **bagian HTTPS ditulis `certbot`** | 80, 443 |
| `app` (Docker, dibangun dari [Dockerfile](../../Dockerfile)) | API `/api/*` + file frontend (PWA) dari satu proses | **`127.0.0.1:8080` saja** (tidak terjangkau dari luar server) |
| `db` (Docker, `postgres:17-alpine`) | database | tidak dibuka ke host |

File: [docker-compose.prod.yml](../../docker-compose.prod.yml) (hanya `app` + `db`), [Dockerfile](../../Dockerfile), [deploy/nginx.conf](../../deploy/nginx.conf), [.env.example](../../.env.example) (akar repositori), [scripts/backup.sh](../../scripts/backup.sh). `docker-compose.yml` (Postgres dev di `127.0.0.1:5433`) **tidak** dipakai di produksi. HTTPS/sertifikat **tidak** ditulis di repositori ini: `certbot --nginx` menambahkannya ke konfigurasi nginx di server (lihat di bawah).

## Satu binary: bagaimana frontend ikut

- `Dockerfile` bertahap: (1) Node membangun `frontend/dist`, (2) Go menyalinnya ke `backend/internal/web/dist` lalu `go build` (paket `internal/web` memakai `go:embed`), (3) image akhir kecil (Alpine, pengguna non-root) berisi satu binary.
- Di luar Docker: `cd frontend && npm run build`, salin isi `frontend/dist/` ke `backend/internal/web/dist/`, lalu `cd backend && go build ./cmd/server`. Tanpa langkah salin, binary tetap jalan dan hanya menyajikan API (halaman web menjawab 404 dengan pesan petunjuk). Isi folder `dist` tidak di-commit (hanya `.gitkeep`).
- Aturan penyajian: `/api/*` ke API (rute API yang tidak ada = JSON `404`); berkas yang ada disajikan apa adanya; jalur lain **tanpa ekstensi** kembali ke `index.html` (navigasi SPA). Jalur beralur ekstensi yang tidak ada = `404`.
- **Cache**: `assets/*` (nama berhash) `Cache-Control: public, max-age=31536000, immutable`; `index.html`, `sw.js`, `registerSW.js`, `manifest.webmanifest`, dan berkas lain `no-cache` agar PWA mengambil versi baru setelah rilis.
- Header keamanan pada semua jawaban: `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: same-origin`, `Content-Security-Policy` ketat (`default-src 'self'`, `style-src 'self' 'unsafe-inline'` karena pustaka UI menyisipkan gaya, `img-src 'self' data:`, `frame-ancestors 'none'`). HSTS dipasang oleh nginx.

## Langkah pertama (server baru)

Prasyarat: Linux dengan Docker Engine + Compose v2 dan nginx; DNS `A`/`AAAA` domain mengarah ke server; port 80 dan 443 terbuka; `certbot` dengan plugin nginx (`python3-certbot-nginx`).

```bash
git clone <repo> kasirgesit && cd kasirgesit
cp .env.example .env
# isi .env (lihat tabel). Bangkitkan rahasia: openssl rand -hex 32
docker compose -f docker-compose.prod.yml up -d --build
docker compose -f docker-compose.prod.yml ps          # app dan db "healthy"
curl http://127.0.0.1:8080/api/health                 # {"status":"ok"}
```

Lalu pasang nginx dan HTTPS (lihat bagian berikut).

**Tahap 7:** tidak ada lagi admin/toko awal dari `.env` (`ADMIN_*` dan `STORE_NAME` dihapus). Buka `https://DOMAIN/platform`, masuk dengan `PLATFORM_ADMIN_USERNAME` / `PLATFORM_ADMIN_PASSWORD` (dipakai **sekali**, saat belum ada platform admin; mengubahnya di `.env` sesudahnya tidak mengganti sandi yang sudah dibuat), lalu buat tenant (usaha), toko pertama, dan akun owner dari sana. Pengguna toko masuk di `https://DOMAIN` dengan kode usaha.

### nginx dan HTTPS

[deploy/nginx.conf](../../deploy/nginx.conf) hanya berisi **satu blok `server` HTTP (port 80)**: kompresi, batas ukuran body, dan `proxy_pass http://127.0.0.1:8080`. Tidak ada konfigurasi TLS di sana; certbot yang menulisnya.

```bash
sudo cp deploy/nginx.conf /etc/nginx/conf.d/kasirgesit.conf        # atau sites-available + symlink
sudo sed -i 's/app.kasirgesit.com/DOMAINANDA/' /etc/nginx/conf.d/kasirgesit.conf    # bila domain berbeda
sudo nginx -t && sudo systemctl reload nginx
curl -H "Host: DOMAINANDA" http://127.0.0.1/api/health                # {"status":"ok"} lewat nginx (HTTP)

sudo certbot --nginx -d DOMAINANDA                                    # terbitkan sertifikat + tulis blok 443 + alihkan HTTP ke HTTPS
sudo certbot renew --dry-run                                          # pastikan perpanjangan otomatis jalan
```

Sesudah certbot, **periksa hasilnya**: `sudo nginx -T | less` seharusnya memuat `listen 443 ssl`, jalur sertifikat, dan pengalihan 301 dari port 80. Batas laju per IP (`limit_req`, tahap 19) dan `server_tokens off` sudah ada di berkas ini; certbot menyalinnya ke blok 443. Tambahkan HSTS di blok 443 (`add_header Strict-Transport-Security "max-age=31536000" always;`) setelah HTTPS terbukti stabil. Header keamanan lain (CSP, X-Frame-Options, dll.) sudah dikirim aplikasi.

Hal penting di konfigurasi itu (jangan dihapus, dan pertahankan bila certbot menyalin blok):
- `proxy_set_header X-Forwarded-For $remote_addr;` **menimpa** header dari klien. Server (`TRUSTED_PROXY=true`) memakai entri terakhir sebagai IP klien untuk pembatas login; tanpa baris ini klien bisa memalsukannya.
- `Host`, `X-Forwarded-Proto` diteruskan; `proxy_read_timeout` 60 detik; `client_max_body_size 2m` (impor CSV ≤ 1 MiB).
- Cache **tidak** diatur di nginx: aplikasi sudah mengirim `Cache-Control` yang benar (`assets/*` immutable, `sw.js`/`index.html` no-cache). Jangan menambah `expires` atau `proxy_cache` pada `sw.js` dan `index.html`, karena PWA tidak akan memperbarui diri.

### Cloudflare di depan nginx (tahap 19c)
Bila domain memakai Cloudflare (proxy oranye), alamat yang tersambung ke nginx adalah **alamat Cloudflare**, bukan pengguna. Tanpa penanganan khusus, `limit_req` dan pembatas login per IP melihat semua pengguna sebagai segelintir IP yang sama. Pulihkan IP asli dari header `CF-Connecting-IP`, hanya dari alamat Cloudflare:

```bash
sudo bash scripts/cloudflare-realip.sh        # menulis /etc/nginx/conf.d/cloudflare-realip.conf dari daftar resmi Cloudflare
sudo nginx -t && sudo systemctl reload nginx
```
Setelah itu `$remote_addr` di nginx = IP pengguna sebenarnya, sehingga `X-Forwarded-For $remote_addr` (dan pembatas login di aplikasi) benar kembali. Header `CF-Connecting-IP` hanya dipercaya bila sambungan datang dari rentang Cloudflare, jadi tidak bisa dipalsukan dari luar. Ulangi skrip bila Cloudflare mengubah rentangnya (jarang; boleh dijadwalkan bulanan lewat cron).

**Wajib: tutup jalur langsung ke server.** Bila server masih bisa dijangkau langsung lewat IP-nya, penyerang melewati Cloudflare (dan WAF-nya). Izinkan port 80/443 **hanya dari rentang Cloudflare**, mis. dengan ufw:
```bash
for ip in $(curl -fsS https://www.cloudflare.com/ips-v4 https://www.cloudflare.com/ips-v6); do
  sudo ufw allow from "$ip" to any port 80,443 proto tcp
done
```
(dan jangan ada aturan `allow 80,443` untuk semua alamat). Untuk SSH tetap atur terpisah agar tidak terkunci.

Pengaturan di dasbor Cloudflare:
- **SSL/TLS: Full (strict)**, dengan sertifikat dari certbot di server (atau Cloudflare Origin CA). Jangan "Flexible" (Cloudflare ke server tanpa TLS).
- **Cache Rule: Bypass cache** untuk `/api/*`, `/sw.js`, `/index.html`, dan `/manifest.webmanifest`. Cloudflare menyimpan berkas statis `.js` di edge secara bawaan; `sw.js` dan `index.html` yang basi membuat PWA tidak bisa memperbarui diri, dan jawaban API tidak boleh disimpan. `assets/*` (nama berhash, immutable) boleh di-cache.
- Pembatasan laju di Cloudflare (bila ada) bersifat tambahan; batas per pengguna dan per akun tetap dijaga aplikasi.

Memastikan IP benar: dari HP kasir buka situs, lalu `sudo tail /var/log/nginx/access.log`; IP di baris itu harus IP pengguna (bukan `104.x`/`172.x` milik Cloudflare). Untuk mengamati dampak batas laju sebelum menegakkannya, aktifkan sementara `limit_req_dry_run on;` di nginx.conf (baris komentar sudah tersedia): nginx hanya mencatat `limiting requests, dry run` di `error.log`. Respons `429` dari nginx **tidak** sampai ke aplikasi, jadi tidak ada di log logrus.

### Variabel `.env` (akar repositori)

| Variabel | Wajib | Arti |
| --- | --- | --- |
| `DOMAIN` | ya | nama domain tanpa `https://` (produksi: `app.kasirgesit.com`); dipakai untuk `CORS_ORIGINS` (`https://DOMAIN`) |
| `POSTGRES_PASSWORD` | ya | sandi database. **Pakai heksadesimal** (`openssl rand -hex 24`): sandi dengan spasi atau tanda kutip merusak DSN |
| `JWT_SECRET` | ya | ≥ 32 karakter acak (`openssl rand -hex 32`). Mengganti nilainya mengeluarkan semua pengguna (token lama tidak berlaku) |
| `PLATFORM_ADMIN_USERNAME` / `PLATFORM_ADMIN_PASSWORD` | disarankan (tahap 7) | platform admin pertama (sandi ≥ 12 karakter); dipakai sekali, saat belum ada platform admin. Bila kosong, server tetap jalan tetapi tanpa platform admin (konsol `/platform` tidak bisa dimasuki; tenant tetap bisa dibuat lewat `cmd/seed-tenant`); bila diisi kurang dari 12 karakter, server menolak start |
| `ACTIVITY_RETENTION_DAYS` | tidak | masa simpan log aktivitas dalam hari (tahap 18); bawaan 183 (sekitar 6 bulan), `0` = tanpa batas. Catatan lebih tua dihapus otomatis tiap hari |
| `RATE_USER_BURST` / `RATE_USER_PER_SEC` | tidak | token bucket per pengguna (tahap 19): kapasitas (bawaan 120) dan isi ulang per detik (bawaan 20); `0` = nonaktif. Rincian: [security.md](security.md#pembatas-laju-tahap-19) |
| `LOG_FILE` | tidak | berkas log peringatan/galat (tahap 20). Di Docker, compose menetapkannya tetap ke `/var/log/kasirgesit/app.log` (di volume `applogs`) dan **tidak membaca `LOG_FILE` dari `.env`**; di luar Docker bawaannya `logs/app.log` relatif terhadap direktori kerja; `off` = hanya konsol |
| `APP_PORT` | tidak | port `app` di `127.0.0.1` host (bawaan 8080); samakan dengan `proxy_pass` nginx |

`DB_DSN`, `CORS_ORIGINS`, `PORT`, dan `TRUSTED_PROXY=true` diatur oleh `docker-compose.prod.yml`; tidak perlu diisi di `.env`.

## Memperbarui (rilis baru)

```bash
git pull
docker compose -f docker-compose.prod.yml up -d --build
```

Skema database diperbarui otomatis saat `app` start (`AutoMigrate` hanya **menambah** tabel/kolom, tidak pernah menghapus). **Backup dulu** sebelum rilis yang mengubah skema. Perangkat kasir mengambil versi baru sendiri (service worker `autoUpdate`) saat online; transaksi offline tidak hilang karena tersimpan di IndexedDB.

**Rilis tahap 7 (belum ada data produksi):** skema berubah besar (tenant, `users.store_id` dihapus) dan **tidak ada migrasi data**. Database dibuat ulang: `docker compose -f docker-compose.prod.yml down -v` (menghapus volume `pgdata`), set `PLATFORM_ADMIN_*` di `.env`, lalu `up -d --build`. Sesudah ada data produksi, aturan "backup dulu" di atas berlaku penuh. Tenant pertama dibuat lewat konsol platform (7e).

Rollback: kembalikan commit sebelumnya lalu `up -d --build` lagi. Kolom/tabel yang sudah ditambahkan dibiarkan (kompatibel mundur). Bila data rusak, pulihkan dari backup (di bawah). **Pengecualian:** rollback ke versi sebelum tahap 7 tidak kompatibel (skema satu-toko berbeda); mundur ke sana berarti membuat ulang database.

## Backup dan pemulihan

```bash
./scripts/backup.sh                    # tulis backups/kasirgesit-YYYYMMDD-HHMMSS.dump, simpan 14 hari terakhir
```

- Format `pg_dump -Fc` (terkompresi). Folder `backups/` tidak di-commit. Variabel `BACKUP_DIR` dan `KEEP_DAYS` mengubah lokasi dan lama simpan.
- **Jadwalkan** (cron harian jam 02.00): `0 2 * * * cd /opt/kasirgesit && ./scripts/backup.sh >> backups/backup.log 2>&1`.
- **Salin keluar server** (rsync/rclone/unggah ke penyimpanan lain). Backup di disk yang sama dengan database tidak melindungi dari disk rusak.
- Pulihkan (menimpa isi database!):

```bash
docker compose -f docker-compose.prod.yml stop app
docker compose -f docker-compose.prod.yml exec -T db dropdb -U kasirgesit --if-exists kasirgesit
docker compose -f docker-compose.prod.yml exec -T db createdb -U kasirgesit kasirgesit
docker compose -f docker-compose.prod.yml exec -T db pg_restore -U kasirgesit -d kasirgesit --no-owner < backups/FILE.dump
docker compose -f docker-compose.prod.yml start app
```

Uji pemulihan secara berkala di server lain; backup yang tidak pernah dicoba pulihkan belum bisa dipercaya.

## Pemantauan sederhana

- `GET /api/health` memeriksa koneksi database: `200 {"status":"ok"}` atau `503`. Dipakai `healthcheck` Docker dan bisa dipantau layanan uptime luar.
- Log konsol: `docker compose -f docker-compose.prod.yml logs -f app`. Log peringatan dan galat (logrus, tahap 20) juga ditulis ke berkas di volume `applogs`: `docker compose -f docker-compose.prod.yml exec app tail -n 100 /var/log/kasirgesit/app.log` (JSON per baris; dirotasi otomatis 20 MB x 5 cadangan, 30 hari, tanpa perlu `logrotate`).

## Catatan keamanan produksi

- Hanya nginx yang menghadap internet. `app` terikat ke `127.0.0.1` dan `db` tidak dibuka. **Jangan** mengubah pemetaan port `app` menjadi `0.0.0.0` / `8080:8080`: `TRUSTED_PROXY=true` percaya `X-Forwarded-For`, sehingga `app` yang terbuka langsung memungkinkan IP login dipalsukan.
- Sertifikat dan perpanjangannya (timer `certbot renew`) menjadi tanggung jawab Anda; periksa dengan `certbot renew --dry-run`. Sampai HTTPS aktif, login dan token berjalan di HTTP polos, jadi jangan pakai data nyata sebelum certbot selesai.
- Ganti sandi admin awal setelah masuk pertama kali lewat `PUT /api/users/{id}` (halaman kelola pengguna belum ada).

## Uji lokal

```bash
APP_PORT=8099 docker compose -p kg_test -f docker-compose.prod.yml up -d --build
curl http://127.0.0.1:8099/api/health
docker compose -p kg_test -f docker-compose.prod.yml down -v     # bersihkan, termasuk volume
```

Buka `http://localhost:8099` di Chrome: `localhost` adalah konteks aman, jadi service worker dan uji offline/PWA bisa dicoba tanpa HTTPS. Uji konfigurasi nginx: `nginx -t`. `-p kg_test` memisahkan proyek dari instalasi lain di mesin yang sama.
