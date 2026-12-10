# Kasirgesit (kasirgesit.com)

POS web offline-first. Toko pertama: Hasna Mart.

## Jalankan backend (pengembangan)

```bash
docker compose up -d db            # Postgres di localhost:5433
cd backend
cp .env.example .env               # isi JWT_SECRET (openssl rand -hex 32) dan PLATFORM_ADMIN_PASSWORD
go run ./cmd/server                # http://localhost:8080 (membaca backend/.env otomatis)
```

Saat pertama jalan, tabel dibuat otomatis (GORM AutoMigrate) dan platform admin dibuat dari `PLATFORM_ADMIN_USERNAME` / `PLATFORM_ADMIN_PASSWORD`. Login memakai kode usaha + username + sandi. Bila database dev lama (skema satu-toko) masih ada, buang dulu: `docker compose down -v && docker compose up -d db`. Database baru belum punya tenant: untuk pengembangan buat satu dengan `go run ./cmd/seed-tenant -password '...'` (lihat [dev-workflow.md](backend/doc/dev-workflow.md#tenant-untuk-pengembangan-cmdseed-tenant)); konsol platform untuk membuat tenant menyusul di tahap 7e.

## Jalankan frontend (pengembangan)

```bash
cd frontend
npm install
npm run dev        # http://localhost:5173, /api diteruskan ke backend :8080
```

Uji mode offline dan PWA memakai build: `npm run build && npm run preview` (http://localhost:4173), lalu DevTools > Network > Offline. Service worker hanya aktif pada build.

Tampilan mengikuti design system Kasirgesit: token ada di `frontend/src/index.css`, komponen shadcn di `frontend/src/components/ui`, komponen POS di `frontend/src/components/pos`.

## Produksi (Docker)

```bash
cp .env.example .env        # isi DOMAIN, POSTGRES_PASSWORD, JWT_SECRET, PLATFORM_ADMIN_PASSWORD
docker compose -f docker-compose.prod.yml up -d --build
./scripts/backup.sh         # backup database (jadwalkan lewat cron)
```

Satu binary Go menyajikan API dan frontend di `127.0.0.1:8080`; pasang nginx di depannya dengan `deploy/nginx.conf` (HTTPS). Rilis, backup, dan pemulihan: [backend/doc/deployment.md](backend/doc/deployment.md).

## API (tahap 1)

| Method | Path | Akses |
| --- | --- | --- |
| GET | `/api/health` | publik |
| POST | `/api/auth/login` | publik (maks 5 gagal / menit per pengguna+IP) |
| GET | `/api/me` | login |
| GET | `/api/store` | admin, kasir |
| GET | `/api/products?q=&category=&since=` | admin, kasir |
| GET | `/api/products/{id}` | admin, kasir |
| POST / PUT / DELETE | `/api/products[/{id}]` | admin |
| GET / POST / PUT | `/api/users[/{id}]` | admin |

Catatan:
- Uang dalam rupiah bulat (`int64`), tanpa desimal.
- `PUT` mengganti seluruh data produk: field yang tidak dikirim menjadi nilai awal.
- `since` (RFC3339) hanya mengembalikan produk yang berubah sesudah waktu itu, termasuk yang dihapus (`deleted_at` terisi). Ini dasar sinkronisasi offline.
