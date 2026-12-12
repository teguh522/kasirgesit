# Cara Kerja Tim

## Aturan: dokumentasi dulu, baru kode

Tujuannya agar semua anggota tim (dan Claude) membangun hal yang sama dengan cara yang sama.

1. **Rencanakan di dokumen.** Sebelum menulis kode, perbarui dokumen yang terdampak di folder ini:

   | Perubahan | Dokumen |
   | --- | --- |
   | Endpoint baru/berubah | [api.md](api.md) |
   | Tabel/kolom/index | [data-model.md](data-model.md) |
   | Data lokal browser, aturan sinkron | [offline-sync.md](offline-sync.md) |
   | Layar, komponen, pola UI | [frontend.md](frontend.md) |
   | Auth, peran, risiko keamanan | [security.md](security.md) |
   | Stack/alur/struktur | [architecture.md](architecture.md) |
   | Tahap dan statusnya | [roadmap.md](roadmap.md) |

2. **Catat di [changelog.md](changelog.md)** satu entri berstatus `Direncanakan` (tanggal, ringkasan, dokumen yang diubah).
3. **Tulis kode** sesuai dokumen. Bila saat mengerjakan ternyata rancangan perlu berubah, **ubah dokumen dulu**, lalu kodenya.
4. **Uji**, lalu ubah entri changelog menjadi `Selesai` dan sesuaikan roadmap.
5. **Tinjau**: pengulas memeriksa bahwa dokumen dan kode cocok. Perubahan tanpa pembaruan dokumen belum dianggap selesai.

Dokumen berbahasa Indonesia, ringkas, memakai tabel dan contoh. Setiap dokumen merujuk file kode terkait dengan tautan relatif.

## Menjalankan lokal

Prasyarat: Go (versi pada `backend/go.mod`), Node 24+, Docker.

```bash
docker compose up -d db                          # Postgres di 127.0.0.1:5433
cd backend
cp .env.example .env                             # isi JWT_SECRET (openssl rand -hex 32), PLATFORM_ADMIN_PASSWORD (>= 12 karakter)
go run ./cmd/server                              # :8080, membaca backend/.env otomatis
go run ./cmd/seed-tenant -password 'rahasia123'  # tenant dev: kode hasnamart, owner admin (sekali; lihat di bawah)

cd ../frontend
npm install
npm run dev                                      # :5173, /api diteruskan ke :8080 (ubah dengan API_PROXY=http://localhost:PORT)
```

### Tenant untuk pengembangan (`cmd/seed-tenant`)

Database baru tidak punya tenant (tenant dibuat lewat konsol platform, tahap 7e). Untuk mengembangkan dan mencoba aplikasi, buat satu tenant dengan perintah ini ([cmd/seed-tenant/main.go](../cmd/seed-tenant/main.go)); jalankan dari folder `backend/`:

```bash
go run ./cmd/seed-tenant -password 'rahasia123'
# pilihan: -code hasnamart -name "Hasna Mart" -owner admin -owner-name Admin -max-stores 0 -max-users 0
```

- Membuat tenant (jenis usaha `retail`, modul dari preset), satu toko dengan nama usaha, dan satu `owner`. Setelah itu masuk di aplikasi dengan **kode usaha** `hasnamart`, username `admin`, dan sandi yang Anda berikan. Sandi juga bisa lewat environment `SEED_PASSWORD` (agar tidak tertinggal di riwayat shell).
- Memakai konfigurasi yang sama dengan server (`backend/.env`, `DB_DSN`), memastikan skema ada, dan **idempoten**: bila kode usaha sudah ada, perintah hanya melapor dan tidak mengubah apa pun.
- **Hanya untuk pengembangan.** Perintah menolak berjalan bila host database bukan `localhost`/`127.0.0.1`/`::1`, kecuali diberi `-force`. Batas `-max-stores`/`-max-users` bawaan 0 (tanpa batas) agar tidak mengganggu pengembangan. Di produksi buat tenant lewat konsol platform.

Variabel lingkungan backend ([.env.example](../.env.example)):

| Variabel | Arti | Default |
| --- | --- | --- |
| `PORT` | port server | `8080` |
| `DB_DSN` | DSN PostgreSQL | Postgres proyek di `localhost:5433` |
| `JWT_SECRET` | rahasia JWT, **wajib ≥ 32 karakter** | (tidak ada) |
| `PLATFORM_ADMIN_USERNAME` / `PLATFORM_ADMIN_PASSWORD` | platform admin pertama (tahap 7); sandi ≥ 12 karakter, kosong = tidak dibuat | `platform` / (kosong) |
| `CORS_ORIGINS` | origin yang diizinkan, dipisah koma | `http://localhost:5173` |
| `ACTIVITY_RETENTION_DAYS` | masa simpan log aktivitas dalam hari (tahap 18); `0` = tanpa batas | `183` |
| `LOG_FILE` | berkas log peringatan/galat logrus (tahap 20); `off` = hanya konsol | `logs/app.log` |
| `RATE_USER_BURST` / `RATE_USER_PER_SEC` | token bucket per pengguna (tahap 19): kapasitas dan isi ulang per detik; `0` pada salah satunya = nonaktif | `120` / `20` |

Tambahan untuk produksi: `TRUSTED_PROXY` (`true` = percaya `X-Forwarded-For` dari proxy; bawaan `false`). Variabel produksi lainnya ada di [deployment.md](deployment.md).

`.env` tidak boleh di-commit (sudah di `.gitignore`).

### Cara konfigurasi dibaca

Saat start, server memuat file `.env` di **direktori kerja** (jalankan dari folder `backend/`) dengan [config.LoadDotEnv](../internal/config/dotenv.go), lalu membaca environment lewat `config.Load`.

- **Variabel environment yang sudah ada menang atas `.env`.** Berguna untuk produksi/Docker (isi lewat environment, tanpa file) dan untuk menimpa satu nilai: `PORT=9000 go run ./cmd/server`.
- File `.env` tidak ada = tidak apa-apa (dilewati). File ada tetapi formatnya salah = server berhenti dengan pesan baris yang salah.
- Format: satu `KEY=nilai` per baris. Baris kosong dan baris berawalan `#` diabaikan. Awalan `export ` boleh. Nilai boleh diapit `"..."` atau `'...'` (tanda kutip dibuang). Nilai dengan spasi (mis. `DB_DSN`) tidak perlu kutip. **Komentar di akhir baris tidak didukung** (`#` bagian dari nilai, karena DSN/sandi bisa memuat `#`).
- Tidak ada ekspansi variabel (`$VAR`) dan tidak ada baris lanjutan.

## Pengujian

**Backend**
```bash
cd backend && gofmt -l . && go vet ./... && go build ./...
```
Uji perilaku dengan curl terhadap server lokal. Skenario minimum untuk endpoint baru: tanpa token (401), peran salah (403), data valid, validasi gagal (422), duplikat (409), data toko lain (404). `go test -p 1 ./...` menjalankan semua tes (`-p 1` wajib: tes database di beberapa paket memakai satu database tes yang sama dan akan saling menimpa bila paralel). Tes yang butuh database (sinkron transaksi, migrasi, tenancy, guard, isolasi tenant) **dilewati** kecuali `TEST_DB_DSN` diisi. Pakai Postgres sekali pakai agar data pengembangan tidak tersentuh:

```bash
docker run -d --rm --name kasirgesit_test_db -e POSTGRES_PASSWORD=test -e POSTGRES_DB=kasirgesit_test -p 127.0.0.1:55433:5432 postgres:17-alpine
cd backend
TEST_DB_DSN="host=127.0.0.1 user=postgres password=test dbname=kasirgesit_test port=55433 sslmode=disable" go test -p 1 ./...
docker stop kasirgesit_test_db     # --rm menghapusnya otomatis
```
Tes **menghapus dan membuat ulang tabel** di database itu. Karena itu tes menolak berjalan bila nama database pada `TEST_DB_DSN` tidak memuat kata `test`. **Jangan** arahkan ke database yang berisi data sungguhan.

**Frontend**
```bash
cd frontend && npx tsc -b && npm test && npm run build
```
`npm test` menjalankan vitest (logika uang: keranjang, kembalian, nomor struk, stok pending). Tambahkan tes untuk setiap logika yang menyentuh uang atau stok.
Uji offline **pada build**: `npm run preview` (http://localhost:4173) → DevTools → Network → Offline → muat ulang. Periksa juga 1280px, 820px, 390px, tema terang dan gelap.

## Aturan kode

- Backend: `net/http` bawaan, GORM, PostgreSQL. Handler tipis; validasi di awal; pesan error Indonesia lewat `httpx.Error`. Filter `store_id` di setiap query.
- Frontend: komponen dari `components/ui` (shadcn) dan `components/pos`. Warna dari token. Baca data dari Dexie.
- Jangan menambah dependensi tanpa alasan; catat dependensi baru yang penting di [architecture.md](architecture.md).
- Jangan commit rahasia atau `.env`.

## Mengelola proses lokal

Hentikan server uji lewat PID dari port (`ss -ltnp | grep :8080`), bukan `pkill node` atau `pkill -f` (bisa mematikan proses lain).

## Template entri perubahan

Salin ke [changelog.md](changelog.md):

```
### YYYY-MM-DD — Judul singkat (Direncanakan | Selesai)
- Apa dan mengapa (1–2 kalimat).
- Dokumen diubah: api.md, data-model.md, ...
- Dampak ke tim: (migrasi, variabel env baru, perilaku yang berubah)
```
