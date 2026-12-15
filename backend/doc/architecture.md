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
│  │  ├─ models/              struct GORM (Store, User, Product, ...; tahap 7: Tenant, UserStore, TenantFeature, PlatformUser)
│  │  ├─ features/            (tahap 7) katalog fitur/modul dan preset jenis usaha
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

## Multi-tenant dan modul (tahap 7)

Kasirgesit akan menjadi SaaS: banyak tenant (usaha), tiap tenant punya beberapa toko.

```
Platform (pengelola Kasirgesit) ── platform_users, konsol /platform
  └─ Tenant: code, business_type, status, batas, fitur aktif
       ├─ Users  (owner | admin | cashier) ── user_stores (akses toko)
       └─ Stores (toko/cabang)
            └─ products, sales, shifts, stock_movements, ... (tetap store_id)
```

- **Satu database bersama.** `tenant_id` hanya di tabel tingkat tenant; data operasional tetap `store_id` (global unik). Detail: [data-model.md](data-model.md#multi-tenant-tahap-7).
- **Login:** kode usaha + username + sandi. Token membawa `tid`, `sid` (toko aktif), `role`, `aud`. `TenantGuard` memeriksa tenant dan toko setiap permintaan ([security.md](security.md#isolasi-tenant-tahap-7)).
- **Peran:** `owner` (seluruh tenant), `admin` dan `cashier` (toko yang diizinkan). Platform admin terpisah dan tidak melihat data transaksi.
- **Produk, stok, dan shift tetap per toko.** Katalog bersama antar cabang belum ada (lihat [roadmap.md](roadmap.md)).
- **Data lokal di browser dipisah per toko** ([offline-sync.md](offline-sync.md#pemisahan-data-per-toko-tahap-7)).

### Modul (fitur) per jenis usaha

Pemilik platform menentukan fitur mana yang terbuka untuk tiap tenant. Aturannya:

- **Katalog fitur ada di kode, bukan di database**: `backend/internal/features` (Go) dan `frontend/src/lib/features.ts` (TypeScript), dengan kunci yang sama. Tiap fitur: `key`, label Indonesia, keterangan, kelompok, dan `core`.
- **Inti (`core`, selalu aktif, tidak tersimpan di database):** `pos.cashier`, `catalog.products`, `shift`, `settings`, `sync`.
- **Modul (bisa dimatikan per tenant):** `inventory.restock` (barang masuk), `inventory.import` (impor CSV), `reports.sales` (laporan penjualan), `reports.stock` (laporan stok), `purchasing` (supplier dan PO, tahap 8), `inventory.opname` (stok opname, tahap 10), `sales.returns` (retur penjualan, tahap 11), `inventory.writeoff` (barang rusak/kedaluwarsa, tahap 22).
- **Preset menurut `business_type`**, juga di kode: `retail` = kelima modul di atas; `restaurant` = kosong dan belum bisa dipilih. Saat tenant dibuat, `tenant_features` diisi dari preset (modul baru yang ditambahkan ke preset **tidak otomatis** menyala untuk tenant yang sudah ada: nyalakan di konsol platform); pemilik platform bisa menyalakan/mematikan modul per tenant di konsol.
- **Penegakan:** backend memakai middleware `RequireFeature("kunci")` per route (`403` bila mati); frontend menyembunyikan menu, rute, tab, dan tombol lewat `hasFeature()`. Daftar fitur dikirim di login dan `GET /api/me` dan disimpan di perangkat untuk offline.
- **Menambah modul baru (mis. restoran) tanpa menyentuh inti:** (1) daftarkan kunci di katalog Go dan TypeScript, (2) tambah tabel/handler dengan `RequireFeature`, (3) tambah halaman/menu dengan properti `feature`, (4) masukkan ke preset jenis usaha yang berhak. Modul restoran dan void/opname memakai jalan ini.
- Ruang lingkup tahap 7: hanya `retail`. Modul restoran **tidak** dibangun; hanya jalurnya yang disiapkan.

## Batasan MVP (disengaja)

- Sampai tahap 6: satu toko (`store_id = 1`), tetapi semua tabel dan query sudah memakai `store_id`. Sejak tahap 7: banyak tenant dan toko seperti dijelaskan di atas.
- Perubahan produk dan profil toko hanya online. Penjualan offline sudah ditulis lokal (tahap 3); transaksi dikirim ke server lewat outbox (tahap 4, selesai).
- Satu proses server, rate limit login disimpan di memori proses.
