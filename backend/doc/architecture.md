# Arsitektur

## Gambaran

```
 Browser (PWA)                                   Server
┌──────────────────────────────┐          ┌──────────────────────────┐
│ React UI (shadcn, design     │          │ Go net/http              │
│ system Kasirgesit)           │          │  middleware: Recover,    │
│        │                     │          │  Logging, CORS, Auth,    │
│        ▼                     │  HTTPS   │  RequireRole             │
│ IndexedDB (Dexie)  ◄─────────┼──────────┤  handlers                │
│  produk, kredensial, meta    │  /api    │        │                 │
│        ▲                     │  JSON    │        ▼                 │
│ Service Worker (cache app)   │          │ GORM ► PostgreSQL        │
└──────────────────────────────┘          └──────────────────────────┘
```

Prinsip: **layar kasir tidak pernah menunggu server.** Ia membaca/menulis IndexedDB. Sinkronisasi berjalan di latar belakang saat ada internet.

## Stack

| Lapisan | Pilihan | Catatan |
| --- | --- | --- |
| Backend | Go, `net/http` bawaan | Routing pola Go 1.22+ (`"POST /api/products"`). Tanpa framework router. |
| ORM | GORM + driver `postgres` | `TranslateError: true` agar duplikat menjadi `gorm.ErrDuplicatedKey`. |
| Database | PostgreSQL 17 | Skema via `AutoMigrate` saat server mulai. |
| Auth | JWT HS256 + bcrypt | Lihat [security.md](security.md). |
| Frontend | React 19, Vite 8, TypeScript | PWA lewat `vite-plugin-pwa` (Workbox `generateSW`). |
| UI | shadcn/ui (base-ui) + Tailwind v4 | Token design system di `frontend/src/index.css`. |
| Data lokal | Dexie (IndexedDB) | Lihat [offline-sync.md](offline-sync.md). |

## Struktur proyek

```
pos/
├─ CLAUDE.md                  aturan kerja untuk Claude dan tim
├─ docker-compose.yml         Postgres dev (127.0.0.1:5433)
├─ docker-compose.prod.yml    produksi: app + db (lihat deployment.md)
├─ Dockerfile                 build bertahap: frontend → binary Go (frontend tertanam)
├─ deploy/nginx.conf          konfigurasi nginx HTTP (proxy ke app); HTTPS oleh certbot
├─ scripts/backup.sh          backup pg_dump dengan retensi
├─ backend/
│  ├─ cmd/server/main.go      wiring: config → DB → handler → routing → server
│  ├─ internal/
│  │  ├─ config/              env + pemuat .env (PORT, DB_DSN, JWT_SECRET, ...)
│  │  ├─ database/            koneksi GORM, AutoMigrate, seed toko+admin
│  │  ├─ models/              struct GORM (Store, User, Product)
│  │  ├─ middleware/          Auth, RequireRole, CORS, Logging, Recover, Chain
│  │  ├─ handlers/            auth, product, user, store
│  │  ├─ web/                 frontend tertanam (go:embed dist) + penyaji SPA/cache/header keamanan
│  │  └─ httpx/               JSON(), Error(), Decode()
│  └─ doc/                    dokumen ini
└─ frontend/
   └─ src/
      ├─ components/ui/       komponen shadcn (disesuaikan)
      ├─ components/pos/      komponen POS (AppShell, CartPanel, PaymentDialog, Receipt, ...)
      ├─ pages/               Login, Cashier, Products, Settings, ComingSoon
      ├─ lib/                 api, auth, localAuth, cart (logika uang), format, settings, utils
      ├─ db/                  db.ts (skema Dexie v2), sales.ts (simpan transaksi), stock.ts (stok pending)
      ├─ sync/                products (pull), SyncProvider
      └─ hooks/               useOnline, useTheme
```

## Alur utama

**Masuk (online):** `POST /api/auth/login` → token JWT + data user disimpan di `localStorage` → hash PBKDF2 kredensial disimpan di IndexedDB (untuk login offline).

**Masuk (offline):** `fetch` gagal (`OfflineError`) → verifikasi hash lokal → sesi lokal tanpa token (`needsOnlineLogin = true`), sinkron ditunda.

**Sinkron produk (pull):** `SyncProvider` memanggil `GET /api/store` dan `GET /api/products?since=` saat online, tiap 60 detik, dan saat tombol sinkron ditekan. Hasil ditulis ke Dexie; kasir membaca dari Dexie.

**Ubah produk (admin):** langsung ke server (wajib online), lalu hasilnya ditulis ke Dexie. Produk dihapus = soft delete di server, dihapus dari Dexie.

## Produksi

Satu proses Go menyajikan API dan file frontend (tertanam) dari origin yang sama, di belakang nginx (HTTPS). Rincian, rilis, dan backup: [deployment.md](deployment.md).

## Batasan MVP (disengaja)

- Satu toko (`store_id = 1`), tetapi semua tabel dan query sudah memakai `store_id`.
- Perubahan produk dan profil toko hanya online. Penjualan offline sudah ditulis lokal (tahap 3); transaksi dikirim ke server lewat outbox (tahap 4, selesai).
- Satu proses server, rate limit login disimpan di memori proses.
