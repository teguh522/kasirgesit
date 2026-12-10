# CLAUDE.md — Kasirgesit (kasirgesit.com)

POS web offline-first. Toko pertama: Hasna Mart. Backend Go, frontend React PWA.
Dokumentasi lengkap ada di [backend/doc/](backend/doc/README.md). Baca indeksnya sebelum mengerjakan apa pun.

## Aturan utama: dokumentasi DULU, baru kode

Setiap fitur baru atau perubahan perilaku wajib dicatat di `backend/doc/` **sebelum** kode ditulis, supaya tim lain sejalan:

1. Buka [backend/doc/README.md](backend/doc/README.md), temukan dokumen yang terdampak.
2. Perbarui dokumen terkait lebih dulu:
   - endpoint baru atau berubah → [api.md](backend/doc/api.md)
   - tabel/field baru → [data-model.md](backend/doc/data-model.md)
   - data lokal di browser atau aturan sinkron → [offline-sync.md](backend/doc/offline-sync.md)
   - layar, komponen, atau pola UI → [frontend.md](backend/doc/frontend.md)
   - auth, peran, atau keamanan → [security.md](backend/doc/security.md)
   - tahap pengerjaan → [roadmap.md](backend/doc/roadmap.md) (ubah status)
3. Tambah satu baris di [changelog.md](backend/doc/changelog.md) (status `Direncanakan`).
4. Baru tulis kode. Setelah selesai dan teruji, ubah status jadi `Selesai` dan koreksi dokumen bila hasil akhir berbeda dari rencana.
5. Kode dan dokumen harus selalu cocok. Bila menemukan dokumen yang tidak sesuai kode, perbaiki dokumennya dalam perubahan yang sama.

Jangan menganggap pekerjaan selesai bila dokumennya belum diperbarui.

## Struktur

```
backend/    Go (net/http bawaan, GORM, PostgreSQL)
  cmd/server/main.go    routing dan wiring
  internal/{config,database,models,middleware,handlers,httpx}
  doc/                  dokumentasi sistem (sumber kebenaran tim)
frontend/   React + Vite + TypeScript PWA, shadcn/ui, Dexie
docker-compose.yml      Postgres dev (port 5433)
docker-compose.prod.yml, Dockerfile, deploy/nginx.conf, scripts/   produksi (backend/doc/deployment.md)
```

## Perintah

```bash
docker compose up -d db                      # Postgres dev
cd backend && go vet ./... && go test -p 1 ./... && go build ./...   # cek backend (-p 1: tes database berbagi satu DB)
cd frontend && npx tsc -b && npm test && npm run build   # cek frontend (tipe, tes, build)
```

Cara menjalankan lengkap: [README.md](README.md).

## Konvensi yang tidak boleh dilanggar

- **Backend memakai `net/http` bawaan.** Tidak ada framework router. Routing pola `"METHOD /path"` di `cmd/server/main.go`. Middleware berbentuk `func(http.Handler) http.Handler` di `internal/middleware`.
- **ORM hanya GORM**, database PostgreSQL. Skema lewat `AutoMigrate` di `internal/database`.
- **Uang = rupiah bulat `int64`**, tanpa desimal. Format tampilan `Rp 18.000` lewat `formatRupiah()` di `frontend/src/lib/format.ts`.
- **ID = UUID string.** ID transaksi dibuat di client agar aman dikirim ulang (idempotent).
- **Tabel data operasional punya `store_id`** dan semua query difilter `store_id` dari token JWT (bukan dari input klien). Sejak tahap 7 (rencana) ada hierarki tenant → toko: `tenant_id` hanya di tabel tingkat tenant, `TenantGuard` memeriksa tenant tiap permintaan, dan fitur per tenant dijaga `RequireFeature` di server serta `hasFeature()` di klien. Rancangan: [architecture.md](backend/doc/architecture.md#multi-tenant-dan-modul-tahap-7).
- **Pesan ke pengguna berbahasa Indonesia**, sapaan "Anda", sebut masalah dan jalan keluarnya. Tanpa emoji.
- **Offline-first:** layar kasir hanya boleh membaca/menulis ke IndexedDB (Dexie). Server dihubungi lewat sinkronisasi, bukan di jalur transaksi.
- **Tampilan mengikuti design system Kasirgesit.** Token ada di `frontend/src/index.css`. Jangan hardcode warna, ambil dari token. Detail: [frontend.md](backend/doc/frontend.md).
- Aksi merusak: tombol `variant="destructive"` (bergaris, bukan merah solid) + ikon + kata kerja + dialog konfirmasi.
- Status tidak boleh hanya warna: selalu kata atau ikon.

## Jebakan yang pernah terjadi

- `npx shadcn@latest add ...` menulis impor `from "cn"` yang salah dan memasang paket npm `cn`. Setelah menambah komponen: `grep -rn 'from "cn"' frontend/src`, ganti ke `@/lib/utils`, lalu `npm uninstall cn`.
- `npx shadcn@latest add <komponen>` untuk komponen yang **sudah ada** menunggu konfirmasi timpa dan menggantung. Cek `ls frontend/src/components/ui` dulu; tambahkan hanya yang belum ada (atau pakai `--overwrite`, lalu perbaiki lagi `button.tsx`).
- Komponen shadcn memakai varian `outline` dan ukuran `icon-sm`; keduanya sudah ditambahkan ke `button.tsx`. Pertahankan.
- TypeScript 7: opsi `baseUrl` sudah dihapus, pakai `paths` saja.
- Kelas Tailwind kustom (`h-touch`, `h-control`, `size-control`, `size-touch`, `num`) harus didefinisikan lewat `@utility` di `frontend/src/index.css`. Kelas yang tidak didefinisikan **diam-diam diabaikan** (tombol jadi mengecil). Setelah memakai kelas kustom baru, cek ukuran aslinya di browser.
- Tinggi tombol hanya 40px atau 48px dan harus sama dalam satu baris/grup ([frontend.md](backend/doc/frontend.md#aturan-tinggi-tombol)).
- Jangan `pkill -f <pola>` (ikut mematikan shell sendiri) dan jangan `pkill node` (mematikan proses Node lain di mesin). Hentikan proses lewat PID dari port (`ss -ltnp | grep :PORT`).
- Port 5433 dipakai Postgres proyek ini; Postgres lain di mesin pengembang memakai 5432 dan 54321. Jangan sentuh.

## Pengujian

- Backend: uji manual dengan curl dan `go test -p 1 ./...` (tes database butuh `TEST_DB_DSN`, lihat [dev-workflow.md](backend/doc/dev-workflow.md); `-p 1` wajib karena beberapa paket memakai database tes yang sama).
- Frontend: `npx tsc -b` harus bersih. Uji offline di Chrome pada build (`npm run build && npm run preview`), bukan `npm run dev`, karena service worker hanya aktif pada build.
- Cek tampilan di 1280px, 820px, dan 390px, tema terang dan gelap.
