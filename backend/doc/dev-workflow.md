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
cp .env.example .env                             # isi JWT_SECRET (openssl rand -hex 32), ADMIN_PASSWORD
set -a; . ./.env; set +a
go run ./cmd/server                              # :8080

cd ../frontend
npm install
npm run dev                                      # :5173, /api diteruskan ke :8080
```

Variabel lingkungan backend ([.env.example](../.env.example)):

| Variabel | Arti | Default |
| --- | --- | --- |
| `PORT` | port server | `8080` |
| `DB_DSN` | DSN PostgreSQL | Postgres proyek di `localhost:5433` |
| `JWT_SECRET` | rahasia JWT, **wajib ≥ 32 karakter** | (tidak ada) |
| `ADMIN_USERNAME` / `ADMIN_PASSWORD` | admin pertama; password wajib ≥ 8 karakter saat belum ada admin | `admin` / (tidak ada) |
| `STORE_NAME` | nama toko saat seed pertama | `Hasna Mart` |
| `CORS_ORIGINS` | origin yang diizinkan, dipisah koma | `http://localhost:5173` |

`.env` tidak boleh di-commit (sudah di `.gitignore`).

## Pengujian

**Backend**
```bash
cd backend && gofmt -l . && go vet ./... && go build ./...
```
Uji perilaku dengan curl terhadap server lokal. Skenario minimum untuk endpoint baru: tanpa token (401), peran salah (403), data valid, validasi gagal (422), duplikat (409), data toko lain (404). Tes otomatis `go test` ditambahkan mulai tahap 4 (idempotensi sinkron dan pengurangan stok).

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
