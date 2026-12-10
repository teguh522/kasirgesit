# Kasirgesit (kasirgesit.com)

POS web offline-first. Toko pertama: Hasna Mart.

## Jalankan backend (pengembangan)

```bash
docker compose up -d db            # Postgres di localhost:5433
cd backend
cp .env.example .env               # isi JWT_SECRET (openssl rand -hex 32) dan ADMIN_PASSWORD
set -a; . ./.env; set +a
go run ./cmd/server                # http://localhost:8080
```

Saat pertama jalan, tabel dibuat otomatis (GORM AutoMigrate) dan admin pertama dibuat dari `ADMIN_USERNAME` / `ADMIN_PASSWORD`.

## Jalankan frontend (pengembangan)

```bash
cd frontend
npm install
npm run dev        # http://localhost:5173, /api diteruskan ke backend :8080
```

Uji mode offline dan PWA memakai build: `npm run build && npm run preview` (http://localhost:4173), lalu DevTools > Network > Offline. Service worker hanya aktif pada build.

Tampilan mengikuti design system Kasirgesit: token ada di `frontend/src/index.css`, komponen shadcn di `frontend/src/components/ui`, komponen POS di `frontend/src/components/pos`.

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
