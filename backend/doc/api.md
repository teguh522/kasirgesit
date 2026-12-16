# API

Basis: `/api`. Semua body JSON UTF-8. Uang berupa bilangan bulat rupiah. Waktu format RFC3339.
Kode sumber: [backend/cmd/server/main.go](../cmd/server/main.go) (routing), [backend/internal/handlers/](../internal/handlers/).

## Konvensi

**Autentikasi:** header `Authorization: Bearer <token>` (JWT dari login). Tanpa/invalid → `401`.

**Peran:** `owner` (tahap 7), `admin`, `cashier`. Peran tidak cukup → `403`. Di tabel dan keterangan endpoint, `admin` berarti **owner dan admin** kecuali ditulis lain (owner mencakup semua hak admin). **Fitur:** endpoint bertanda *fitur* hanya bisa dipakai bila modul itu aktif untuk tenant; bila tidak → `403` `{"error":"Fitur ini belum aktif untuk usaha Anda. Hubungi Kasirgesit."}` ([security.md](security.md#isolasi-tenant-tahap-7)). Tenant ditangguhkan → `403` pada semua endpoint tenant.

**Format error** (selalu pesan Indonesia, menyebut masalah dan jalan keluar):

```json
{ "error": "Barcode wajib diisi. Pindai barcode atau ketik kodenya." }
```

| Status | Arti |
| --- | --- |
| 400 | Body tidak valid / field tak dikenal / format parameter salah |
| 401 | Belum masuk, token kedaluwarsa, atau login salah |
| 403 | Peran tidak berhak |
| 404 | Data tidak ada (atau milik toko lain) |
| 409 | Duplikat (barcode/username) atau aturan bisnis (admin terakhir) |
| 422 | Validasi isian gagal |
| 429 | Terlalu banyak percobaan login, atau bucket laju habis (tahap 19: per pengguna, per akun saat login, dan per IP di nginx). Jawaban dari aplikasi memuat header `Retry-After` (detik); pesan: "Terlalu banyak permintaan. Tunggu beberapa detik lalu coba lagi." |
| 500 | Gangguan server |

Body dibatasi 1 MiB dan **menolak field yang tidak dikenal** (`DisallowUnknownFields`).
Semua data dibatasi ke `store_id` (toko aktif) dari token; klien tidak pernah mengirim `store_id` atau `tenant_id` (kecuali `store_id` pada `switch-store` dan `store_ids` pada pengelolaan pengguna, yang selalu divalidasi terhadap tenant di token).

## Ringkasan endpoint

| Method | Path | Akses | Status |
| --- | --- | --- | --- |
| GET | `/api/health` | publik | Ada |
| POST | `/api/auth/login` | publik | Ada |
| GET | `/api/me` | login | Ada |
| GET | `/api/store` | admin, cashier | Ada |
| PUT | `/api/store` | admin | Ada |
| GET | `/api/products` | admin, cashier | Ada |
| GET | `/api/products/{id}` | admin, cashier | Ada |
| POST | `/api/products` | admin | Ada |
| PUT | `/api/products/{id}` | admin | Ada |
| DELETE | `/api/products/{id}` | admin | Ada |
| GET | `/api/users` | admin (tahap 7: owner) | Ada |
| GET | `/api/activity-logs` | owner | Ada (tahap 15) |
| POST | `/api/users` | admin (tahap 7: owner) | Ada |
| PUT | `/api/users/{id}` | admin (tahap 7: owner) | Ada |
| POST | `/api/sync/transactions` | admin, cashier | Ada (tahap 4) |
| POST | `/api/sync/shifts` | admin, cashier | Ada (tahap 5) |
| POST | `/api/sync/activity` | admin, cashier | Ada (tahap 17) |
| GET | `/api/reports/daily` | admin; fitur `reports.sales` | Ada (tahap 5; rentang tanggal: tahap 5d); fitur: Ada (7a) |
| GET | `/api/reports/stock` | admin; fitur `reports.stock` | Ada (tahap 5e); fitur: Ada (7a) |
| POST | `/api/products/{id}/restock` | admin; fitur `inventory.restock` | Ada (tahap 5b); fitur: Ada (7a) |
| GET / POST | `/api/suppliers` | admin; fitur `purchasing` | Ada (tahap 8) |
| PUT / DELETE | `/api/suppliers/{id}` | admin; fitur `purchasing` | Ada (tahap 8) |
| GET / POST | `/api/purchase-orders` | admin; fitur `purchasing` | Ada (tahap 8) |
| GET / PUT | `/api/purchase-orders/{id}` | admin; fitur `purchasing` | Ada (tahap 8) |
| POST | `/api/purchase-orders/{id}/order`, `/receive`, `/close`, `/cancel` | admin; fitur `purchasing` | Ada (tahap 8) |
| GET / POST | `/api/supplier-returns` | admin; fitur `purchasing` | Selesai (tahap 21) |
| GET | `/api/supplier-returns/{id}` | admin; fitur `purchasing` | Selesai (tahap 21) |
| POST | `/api/sync/writeoffs` | admin, cashier; fitur `inventory.writeoff` | Selesai (tahap 22) |
| GET / POST | `/api/writeoffs` | admin; fitur `inventory.writeoff` | Selesai (tahap 22) |
| POST | `/api/writeoffs/{id}/approve`, `/reject` | admin; fitur `inventory.writeoff` | Selesai (tahap 22) |
| GET / POST | `/api/stock-opnames` | admin; fitur `inventory.opname` | Ada (tahap 10a) |
| GET | `/api/stock-opnames/{id}` | admin; fitur `inventory.opname` | Ada (tahap 10a) |
| PUT | `/api/stock-opnames/{id}/items` | admin; fitur `inventory.opname` | Ada (tahap 10a) |
| DELETE | `/api/stock-opnames/{id}/items/{product_id}` | admin; fitur `inventory.opname` | Ada (tahap 10a) |
| POST | `/api/stock-opnames/{id}/complete`, `/cancel` | admin; fitur `inventory.opname` | Ada (tahap 10a) |
| GET | `/api/sales`, `/api/sales/{id}` | admin; fitur `sales.returns` | Ada (tahap 11) |
| POST | `/api/sales/{id}/returns` | admin; fitur `sales.returns` | Ada (tahap 11) |
| GET | `/api/returns`, `/api/returns/{id}` | admin; fitur `sales.returns` | Ada (tahap 11) |
| GET | `/api/shifts/open` | admin; fitur `sales.returns` | Ada (tahap 11) |
| POST | `/api/products/import` | admin; fitur `inventory.import` | Ada (tahap 5b); fitur: Ada (7a) |
| POST | `/api/auth/switch-store` | login | Ada (dikerjakan bersama 7c) |
| POST | `/api/auth/change-password` | login (semua peran) | Ada (tahap 12) |
| GET | `/api/stores` | owner | Ada |
| POST | `/api/stores` | owner | Ada |
| PUT | `/api/stores/{id}` | owner | Ada |
| POST | `/api/platform/auth/login` | publik | Ada |
| GET | `/api/platform/features` | platform | Ada |
| GET | `/api/platform/tenants` | platform | Ada |
| POST | `/api/platform/tenants` | platform | Ada |
| GET | `/api/platform/tenants/{id}` | platform | Ada |
| PUT | `/api/platform/tenants/{id}` | platform | Ada |
| PUT | `/api/platform/tenants/{id}/features` | platform | Ada |
| POST | `/api/platform/tenants/{id}/users/{user_id}/reset-password` | platform | Selesai (tahap 23) |

## Detail

### GET /api/health
`200 {"status":"ok"}` bila server dan database sehat; `503 {"error":"Database tidak dapat dihubungi."}` bila database tidak menjawab (batas 2 detik). Dipakai healthcheck Docker.

### Jalur yang tidak dikenal
`/api/*` yang tidak ada (atau metode HTTP yang tidak didukung): `404 {"error":"Alamat API tidak ditemukan."}`. Jalur lain dilayani frontend tertanam (lihat [deployment.md](deployment.md)).

### POST /api/auth/login
**Tahap 7a (Ada):** Request: `{"tenant_code": "hasnamart", "username": "sari", "password": "1234"}` (password admin/owner atau PIN kasir). `tenant_code` dan `username` tidak peka huruf besar. Kode usaha tidak dikirim lagi oleh klien lama; permintaan tanpa `tenant_code` ditolak `400` ("Isi kode usaha Anda.").

Response `200` (bentuk yang sama dengan `GET /api/me`, ditambah `token`):
```json
{
  "token": "<jwt>",
  "user": {"id": "uuid", "tenant_id": 1, "username": "sari", "name": "Sari", "role": "cashier", "active": true},
  "tenant": {"id": 1, "code": "hasnamart", "name": "Hasna Mart", "business_type": "retail"},
  "stores": [{"id": 1, "name": "Hasna Mart", "address": "..."}],
  "active_store_id": 1,
  "features": ["inventory.restock", "inventory.import", "reports.sales", "reports.stock"]
}
```
- `stores`: toko yang boleh diakses pengguna (owner: semua toko aktif tenant). `active_store_id`: toko di token. Login selalu memilih toko pertama menurut `id`; klien yang mengingat toko terakhir per perangkat memanggil `switch-store` sesudah login (7c).
- `features`: fitur **modul** yang aktif (fitur inti tidak dicantumkan karena selalu aktif).
- Error: `400` `tenant_code` lebih dari 64 karakter atau `username` lebih dari 64 karakter (diperiksa sebelum kunci pembatas dibuat, sejak 2026-12-19; `POST /api/platform/auth/login` juga membatasi `username` 64), `401` salah kredensial atau kode usaha tidak dikenal (**pesan sama**), `403` tenant ditangguhkan atau pengguna tidak punya toko aktif, `429` setelah 5 gagal per menit per tenant+username+IP.

Sebelum tahap 7: request `{"username","password"}`, response `{"token","user":{id,store_id,...}}`.

### POST /api/auth/switch-store (tahap 7c: Ada)
Body: `{"store_id": 2}`. Memeriksa bahwa toko aktif dan boleh diakses pengguna, lalu menerbitkan token baru. Response `200`: sama dengan login (token baru dan `active_store_id`). `403` toko tidak boleh diakses atau nonaktif; `404` toko tidak ada di tenant ini.

### POST /api/auth/change-password (tahap 12)
Pengguna mengganti sandi/PIN **miliknya sendiri**. Semua peran (owner, admin, kasir); tanpa pemeriksaan fitur modul; tenant harus aktif (`TenantGuard`).

Body: `{"current_password": "...", "new_password": "..."}`. Response `200 {"token": "<jwt>"}` (tahap 16; sebelumnya `204`): token **baru** untuk perangkat yang mengganti, karena semua token lama pengguna ini dicabut. Klien wajib menyimpan token baru.
- Sandi lama diperiksa dengan bcrypt. Salah: `401` "Sandi saat ini salah. Periksa lalu coba lagi." Percobaan salah dihitung pada pembatas login yang sama (kunci terpisah `ganti|tenant|username|IP`, 5 per menit) dan memberi `429` "Terlalu banyak percobaan. Tunggu 1 menit lalu coba lagi."; berhasil mereset hitungan.
- Aturan sandi baru sama dengan halaman Pengguna: owner/admin minimal 8 karakter ("Kata sandi baru minimal 8 karakter."), kasir (PIN) minimal 6 ("PIN baru minimal 6 karakter."), maksimal 72 byte (batas bcrypt, `422`). Sandi baru sama dengan yang lama ditolak `422` ("Sandi baru harus berbeda dari sandi saat ini.").
- Token yang sedang dipakai tetap berlaku (tidak ada pencabutan token dari server; lihat [security.md](security.md)). `updated_at` pengguna ikut berubah.

### GET /api/me
Mengembalikan pengguna dari token. Tahap 7a (Ada): response berbentuk sama dengan login tanpa `token` (`user`, `tenant`, `stores`, `active_store_id`, `features`), sehingga klien memperbarui fitur dan daftar toko tanpa login ulang; disimpan di Dexie untuk dipakai offline. `401` bila user nonaktif/tidak ada.

### GET /api/store
`{id, name, address, footer, created_at, updated_at}`. Dipakai untuk nama toko di header (dan struk di tahap 3).

### PUT /api/store (admin)
Mengubah profil toko yang dipakai di header dan struk. Body: `name`* (maks 100 karakter), `address` (maks 255), `footer` (maks 255, catatan kaki struk). Field yang tidak dikirim menjadi kosong (mengganti seluruh profil). `422` bila nama kosong atau terlalu panjang. Response `200`: profil toko seperti `GET /api/store`.

### GET /api/products
Query:
- `q`: cari di nama (tak peka huruf) atau barcode (substring).
- `category`: kategori persis.
- `since`: RFC3339. Hanya produk dengan `updated_at > since`, **termasuk yang dihapus** (`deleted_at` terisi). Dasar pull sinkron.

Urutan `updated_at ASC, name ASC`, maksimum 5000 baris per permintaan.
Response: array produk.

```json
{
  "id": "uuid", "store_id": 1, "barcode": "8991234500011", "name": "Indomie Goreng",
  "category": "Makanan", "unit": "pcs", "cost_price": 3000, "sell_price": 3500,
  "stock": 40, "min_stock": 5, "active": true,
  "created_at": "...", "updated_at": "...", "deleted_at": "..." 
}
```

`deleted_at` hanya muncul bila produk terhapus (hanya pada query `since`).

### POST /api/products (admin) → 201
Body: `barcode`*, `name`*, `category` (dirapikan server, lihat bawah), `unit` (default `pcs`), `cost_price`, `sell_price`, `stock`, `min_stock`, `active`.

**Kategori dirapikan (tahap 14):** pada tambah, ubah, dan impor produk, `category` dibersihkan (spasi tepi dibuang, spasi ganda jadi satu). Bila produk lain di toko yang sama (belum dihapus) sudah memakai kategori yang sama tanpa membedakan huruf besar/kecil, ejaan yang paling banyak dipakai di sana dipakai, sehingga "makanan", "MAKANAN", dan "Makanan" tidak lagi menjadi tiga kategori. Respons memuat nilai akhir yang tersimpan. Pada impor, baris dalam satu berkas juga diseragamkan (ejaan pertama menang).
Barcode boleh dibuat otomatis oleh klien (EAN-13 berawalan `200`); server memperlakukannya seperti barcode biasa. `*` wajib. Harga dan stok minimum tidak boleh minus. `409` bila barcode sudah dipakai produk aktif di toko yang sama.

### PUT /api/products/{id} (admin)
**Mengganti seluruh data**: field yang tidak dikirim kembali ke nilai awal (mis. `cost_price` menjadi 0). Validasi sama dengan POST.

### DELETE /api/products/{id} (admin) → 204
Soft delete. Barcode yang sudah dihapus bisa dipakai lagi (unique index hanya untuk baris `deleted_at IS NULL`). `404` bila tidak ada.

### POST /api/products/{id}/restock (admin) → 200
**Status: Selesai (tahap 5b).** Barang masuk: menambah stok satu produk. Kode: `backend/internal/handlers/stock.go`.

Body: `qty`* (bilangan bulat 1 sampai 1.000.000), `cost_price` (opsional, ≥ 0; bila dikirim, harga beli produk diganti nilai ini), `note` (opsional, ≤ 200 karakter). Field lain ditolak.

Dalam satu transaksi database: `stock = stock + qty` (atomik, boleh memulihkan stok minus), `updated_at` naik (agar pull sinkron membawa stok baru), harga beli diperbarui bila dikirim, dan satu baris `stock_movements` (`reason = restock`, `qty_change = +qty`, `note`). Response: produk terbaru (bentuk sama dengan `GET /api/products/{id}`).
Error: `422` qty/harga/catatan tidak valid; `404` produk tidak ada, sudah dihapus, atau milik toko lain.
Pengiriman ganda (klik dua kali) menambah dua kali: tombol di UI dinonaktifkan selama proses, dan tidak ada kunci idempotensi di MVP.

### POST /api/products/import (admin) → 200
**Status: Selesai (tahap 5b).** Impor massal dari baris CSV yang sudah di-parse di klien. Kode: `backend/internal/handlers/import.go`.

```json
{ "rows": [{"barcode": "8991234500011", "name": "Indomie Goreng", "category": "Makanan", "unit": "pcs",
            "cost_price": 3000, "sell_price": 3500, "stock": 40, "min_stock": 5}] }
```
Maksimum **1000 baris** per permintaan. Tiap baris divalidasi seperti `POST /api/products` ditambah: `barcode` ≤ 64 dan `name` ≤ 200 karakter, harga ≤ 1.000.000.000.000, `0 ≤ stock ≤ 1.000.000`, `min_stock ≥ 0`, dan barcode tidak boleh kembar di dalam file.

Aturan (upsert menurut barcode, per toko, hanya produk yang belum dihapus):
- Barcode **belum ada** → produk baru, `stock` dari file.
- Barcode **sudah ada** → perbarui `name`, `category`, `unit`, `cost_price`, `sell_price`, `min_stock`. **`stock` pada file diabaikan** untuk produk yang sudah ada (ubah stok lewat Barang masuk atau form produk) agar impor ulang tidak menimpa stok hasil penjualan.
- **Semua atau tidak sama sekali**: satu baris tidak valid membatalkan seluruh impor.

Response `200`: `{"created": 12, "updated": 3}`.
Response `422` bila ada baris tidak valid: `{"error": "Ada 2 baris yang perlu diperbaiki. Tidak ada produk yang diimpor.", "rows": [{"row": 4, "error": "Harga jual tidak boleh minus."}]}`. `row` adalah urutan baris data di file (1 = baris data pertama setelah judul kolom). Hanya 50 galat pertama dikirim. `400` bila `rows` kosong atau lebih dari 1000.
Stok awal produk baru **tidak** menulis kartu stok (sama dengan `POST /api/products`).

### GET /api/users (admin; tahap 7: owner)
Array user toko, urut nama. `password_hash` tidak pernah dikirim. **Tahap 7a (Ada):** hanya `owner`; array **seluruh pengguna tenant**. Setiap pengguna memuat `store_ids` (toko yang boleh diakses; array kosong untuk `owner` karena otomatis semua toko). **Ada (7b).**

### POST /api/users (admin; tahap 7: owner) → 201
Body: `username`*, `name`*, `role`* (`admin`|`cashier`), `password`*. Sandi admin/owner minimal 8 karakter, PIN kasir minimal 6 ("PIN kasir minimal 6 karakter."; PIN lama 4 angka tetap bisa dipakai masuk sampai diganti). **Tahap 7:** hanya `owner` yang boleh; `role` boleh `admin`|`cashier` (`owner` ditolak `422`; owner tambahan dibuat lewat konsol platform); `409` username sudah dipakai di tenant. **Ada (7b):** wajib `store_ids`* (array, minimal satu toko milik tenant, duplikat diabaikan; `422` bila kosong atau ada toko bukan milik tenant) dan `409` bila jumlah pengguna aktif sudah mencapai `max_users` ("Batas jumlah pengguna paket Anda tercapai. Hubungi Kasirgesit untuk menambah."). Response memuat `store_ids`.

### PUT /api/users/{id} (admin; tahap 7: owner)
Body sama; `password` kosong = tidak diubah; `active` opsional. **Ada:** `store_ids` opsional (tidak dikirim = akses tidak berubah; dikirim = mengganti seluruh akses, aturan sama dengan POST; diabaikan untuk `owner`). `409` bila menonaktifkan owner aktif terakhir; peran `owner` tidak bisa diubah menjadi peran lain (`409`) dan peran lain tidak bisa dijadikan `owner` (`422`); `409` bila mengaktifkan kembali pengguna melewati `max_users`. Batas dihitung dari pengguna **aktif**, dengan baris tenant dikunci agar permintaan serentak tidak melewati batas.

### GET /api/stores (owner; Ada)
Semua toko tenant termasuk yang nonaktif (ditandai `active`), urut id. `[{id, name, address, footer, active, ...}]`. Pengguna biasa memakai `stores` dari login atau `/api/me`.

### POST /api/stores (owner; Ada) → 201
Body: `name`* (≤ 100), `address` (≤ 255), `footer` (≤ 255). Toko dibuat milik tenant dari token. `409` bila toko **aktif** sudah mencapai `max_stores` ("Batas jumlah toko paket Anda tercapai. Hubungi Kasirgesit untuk menambah.").

### PUT /api/stores/{id} (owner; Ada)
Body: `name`*, `address`, `footer`, `active`. Menonaktifkan toko: `409` bila itu satu-satunya toko aktif tenant; mengaktifkan kembali: `409` bila melewati `max_stores`. `404` bila toko bukan milik tenant. (`PUT /api/store` tetap mengubah profil toko **aktif** untuk admin.)

## Konsol platform (tahap 7: Ada)

Hanya untuk pengelola Kasirgesit (`platform_users`). Token `aud = platform`; token tenant ditolak (`401`) dan sebaliknya. Tidak bisa dipakai untuk membaca data transaksi tenant. Kode: `backend/internal/handlers/platform.go`.

### POST /api/platform/auth/login
`{"username","password"}` → `200 {"token","user":{id,username,name}}`. Pembatas 5 gagal per menit per `platform|username|IP`.

### GET /api/platform/features
Katalog fitur dan preset dari kode: `{"features":[{"key","label","description","group","core":false}], "presets":{"retail":["inventory.restock",...],"restaurant":[]}}`. Fitur inti (`core: true`) tidak bisa dimatikan.

### GET /api/platform/tenants
Array tenant: `{id, code, name, business_type, status, max_stores, max_users, store_count, user_count, active_user_count, created_at}`. `user_count` = semua pengguna (termasuk nonaktif); **`active_user_count`** (tahap 23) = pengguna dengan `active = true`, yaitu angka yang dibandingkan dengan `max_users` (batas pengguna hanya menghitung yang aktif).

### POST /api/platform/tenants → 201
Membuat tenant, toko pertama, owner, dan fitur dari preset, dalam satu transaksi database. Body: `code`* (huruf kecil `a-z0-9-`, 3-30), `name`*, `business_type`* (`retail`; `restaurant` ditolak `422` sampai modulnya ada), `store_name` (bawaan = `name`), `owner_username`*, `owner_name`*, `owner_password`* (≥ 8 karakter), `max_stores`, `max_users` (bawaan 1 dan 5). `409` bila `code` sudah dipakai. Response: tenant seperti di daftar.

### GET /api/platform/tenants/{id}
Tenant + `stores` (id, name, active) + `features` (kunci yang aktif) + (tahap 23) `users`: daftar pengguna tenant `{id, username, name, role, active}` urut peran (`owner`, `admin`, `cashier`) lalu nama. Tanpa hash sandi dan tanpa data transaksi; hanya akun.

### POST /api/platform/tenants/{id}/users/{user_id}/reset-password (tahap 23)
Mengatur ulang sandi pengguna tenant yang lupa sandi (owner, admin, atau kasir). Tanpa body. Server membuat **sandi sementara acak** (`crypto/rand`): owner/admin 12 karakter dari huruf dan angka tanpa yang mirip (tanpa `0 O 1 l I`), kasir PIN 6 angka. Dalam satu transaksi: simpan hash bcrypt, naikkan `token_version` (semua sesi pengguna itu dicabut) dan kosongkan cache `TenantGuard`. Balasan `200 {"username","name","role","password"}` dengan `Cache-Control: no-store`; **sandi hanya muncul di balasan ini** dan tidak disimpan atau dicatat di log mana pun. `404` bila tenant atau pengguna tidak ada atau pengguna bukan milik tenant itu; `409` bila pengguna nonaktif ("Aktifkan dulu lewat halaman Pengguna milik owner."). Tenant yang ditangguhkan tetap boleh. Dicatat di log aktivitas tenant (`auth.password_reset`, tingkat usaha, pelaku = id pengelola platform dengan peran `platform`).

### PUT /api/platform/tenants/{id}
Body: `name`, `status` (`active`|`suspended`), `max_stores`, `max_users`, dan (tahap 24, opsional; field yang tidak dikirim tidak diubah) `plan` (`""`|`monthly`|`yearly`), `subscription_start`, `subscription_end` (`YYYY-MM-DD`). Validasi: bila `plan` kosong kedua tanggal harus kosong (tanpa batas); bila `plan` diisi kedua tanggal wajib, format valid, dan akhir >= mulai (`422`). Dicatat di log aktivitas (`subscription.update`). Daftar dan detail tenant memuat `plan`, `subscription_start`, `subscription_end`, `subscription_state` (`none`|`active`|`expiring`|`grace`|`expired`) dan `days_left` (null bila tanpa batas). Aturan status: `days_left` = akhir - hari ini (Asia/Jakarta); > 7 `active`; 0..7 `expiring` (banner kuning); -1..-3 `grace` (masa tenggang 3 hari, masih bisa dipakai, banner merah); < -3 `expired` (ditolak `403` "Masa langganan usaha Anda sudah habis. Hubungi Kasirgesit untuk perpanjangan." di semua endpoint tenant dan login). Sesi (`login`, `switch-store`, `GET /api/me`) memuat `subscription {plan, start, end}`. `business_type` tidak bisa diubah setelah dibuat (mengubah jenis usaha berarti mengganti set fitur; lakukan lewat daftar fitur). Menangguhkan tenant berlaku paling lambat 30 detik di semua perangkatnya.

### PUT /api/platform/tenants/{id}/features
Body: `{"features": ["inventory.restock", "reports.sales"]}`. Mengganti daftar fitur **modul** yang aktif. Kunci yang tidak ada di katalog atau fitur inti ditolak `422`. Mematikan fitur tidak menghapus data; menyalakannya kembali memulihkan akses.

## POST /api/sync/transactions (admin, cashier)

**Status: Selesai (tahap 4).** Mengirim transaksi yang dibuat di perangkat (offline). **Idempoten**: mengirim ulang transaksi yang sama aman. Kode: `backend/internal/handlers/sync.go`.

### Request
Maksimum 100 transaksi per permintaan (klien mengirim ≤ 50). Bentuk harus persis seperti ini (field tak dikenal ditolak):

```json
{
  "device_id": "UABY",
  "sales": [{
    "id": "uuid-dari-client",
    "receipt_no": "UABY-20261210-0001",
    "cashier_id": "uuid-user-kasir",
    "shift_id": null,
    "sold_at": "2026-12-10T09:30:00+07:00",
    "subtotal": 52000, "discount": 2000, "total": 50000, "paid": 100000, "change": 50000,
    "items": [{"product_id": "uuid", "barcode": "8999909000011", "name": "Kopi Susu", "qty": 2,
               "unit_price": 18000, "cost_price": 12000, "discount": 0, "line_total": 36000}],
    "payments": [{"method": "cash", "amount": 50000}]
  }]
}
```

### Response `200`
Satu hasil per transaksi, **urutan sama dengan request**. Satu transaksi gagal tidak menggagalkan yang lain, dan transaksi yang sudah berstatus `created` tidak ikut dibatalkan.

```json
{ "results": [
  {"id": "uuid-1", "status": "created"},
  {"id": "uuid-2", "status": "duplicate"},
  {"id": "uuid-3", "status": "rejected", "error": "Total tidak cocok dengan subtotal dikurangi diskon."}
] }
```

| status | Arti | Perilaku klien |
| --- | --- | --- |
| `created` | Tersimpan; stok dikurangi | tandai `synced` |
| `duplicate` | `id` sudah ada di toko ini (terkirim sebelumnya); **tidak ada perubahan** | tandai `synced` |
| `rejected` | Tidak valid; **tidak ada perubahan data**; `error` berisi alasan (Indonesia) | tandai `failed`, jangan diulang otomatis |
| `error` | Gangguan sementara di server (mis. database); **tidak ada perubahan data**; `error` berisi pesan umum | biarkan `pending`, coba lagi nanti |

Error tingkat permintaan (tidak ada transaksi yang diproses): `400` body tidak valid / `device_id` kosong atau >16 karakter / `sales` kosong / lebih dari 100; `401`; `403`.

### Validasi per transaksi (gagal = `rejected`)
1. `id` berupa UUID; `receipt_no` 1–40 karakter; `sold_at` RFC3339.
2. `cashier_id` adalah pengguna toko ini (aktif atau sudah dinonaktifkan). **Pengirim tidak harus kasir yang sama**: perangkat dipakai bergantian, jadi transaksi kasir A boleh dikirim saat kasir B login. Pengirim dicatat di `synced_by`.
3. `shift_id` boleh `null` (transaksi lama) atau UUID shift yang **sudah ada di toko ini** (`"Shift tidak dikenal. Kirim shift lebih dulu."`). Klien wajib mengirim shift sebelum transaksinya.
4. `items`: 1–200 baris. Tiap baris: `product_id` ada di toko ini (produk yang sudah dihapus tetap dikenali), `qty` 1–9999, `unit_price` dan `cost_price` ≥ 0 (**`cost_price` dari klien diabaikan**: server memakai `products.cost_price` saat ini, tahap 20), `name` tidak kosong, `0 ≤ discount ≤ qty × unit_price`, `line_total = qty × unit_price − discount`.
5. `subtotal = Σ line_total`; `0 ≤ discount ≤ subtotal`; `total = subtotal − discount`.
6. `payments`: 1–3 baris, `method` ∈ `cash`|`qris`|`transfer`, `amount ≥ 0`, `Σ amount = total`.
7. `paid ≥ total` dan `change = paid − total`. Bila tidak ada pembayaran `cash`: `paid = total` dan `change = 0`.
8. Semua nilai uang ≤ 1.000.000.000.000.
9. `receipt_no` belum dipakai transaksi lain di toko ini (`"Nomor struk sudah dipakai transaksi lain."`).

### Harga dari server (tahap 20)
- **`cost_price` per baris selalu diambil server** dari produk (klien hanya mengirimnya untuk kompatibilitas; nilainya tidak dipercaya), sehingga laba kotor tidak bisa dimanipulasi dari perangkat.
- **`unit_price` tidak ditolak** (katalog offline bisa sedikit basi, dan diskon manual lewat kolom `discount` sah). Bila ada baris dengan `unit_price` **lebih rendah dari `products.sell_price` saat ini**, transaksi tetap `created` dan server mencatat **satu** peristiwa `sale.price_below` per transaksi di log aktivitas (maks 5 baris disebut). Owner dapat memeriksanya; penyebab bisa katalog perangkat belum diperbarui atau harga diubah di kasir.

### Efek `created`
Dalam **satu transaksi database per transaksi penjualan**:
1. Sisipkan `sales`, `sale_items`, `payments`.
2. Kurangi `products.stock` secara atomik (`stock = stock - qty`, dijumlahkan per produk) dan **perbarui `products.updated_at`** agar pull sinkron membawa stok barunya. Stok **boleh minus**.
3. Catat satu `stock_movements` per produk (`reason = sale`, `ref_id = sales.id`).

Idempotensi: `INSERT ... ON CONFLICT (id) DO NOTHING`. Bila tidak ada baris yang masuk, hasilnya `duplicate` dan tidak ada perubahan stok. Pengiriman ganda yang bersamaan aman (yang kedua menunggu lalu menjadi `duplicate`).

## POST /api/sync/shifts (admin, cashier)

**Status: Selesai (tahap 5).** Mengirim shift yang dibuka/ditutup di perangkat. **Idempoten** dan boleh dikirim dua kali untuk shift yang sama: sekali saat dibuka, sekali lagi saat ditutup. Kode: `backend/internal/handlers/shift.go`.

### Request
Maksimum 50 shift per permintaan; field tak dikenal ditolak.

```json
{
  "device_id": "UABY",
  "shifts": [{
    "id": "uuid-dari-client",
    "cashier_id": "uuid-pembuka",
    "opened_at": "2026-12-10T08:00:00+07:00",
    "closed_at": "2026-12-10T16:00:00+07:00",
    "opening_cash": 200000,
    "expected_cash": 850000,
    "counted_cash": 845000,
    "note": "Selisih Rp 5.000, uang receh"
  }]
}
```
Shift yang masih terbuka: `closed_at`, `expected_cash`, `counted_cash` bernilai `null`.

### Response `200`
`{"results":[{"id":"...","status":"created"}]}`, urutan sama dengan request.

| status | Arti | Perilaku klien |
| --- | --- | --- |
| `created` | shift baru tersimpan (terbuka atau langsung tertutup) | `synced` |
| `updated` | shift yang terbuka di server kini ditutup | `synced` |
| `duplicate` | tidak ada perubahan (sudah sama, atau sudah tertutup di server) | `synced` |
| `rejected` | tidak valid; `error` berisi alasan | `failed` |
| `error` | gangguan sementara | tetap `pending` |

Error tingkat permintaan: `400` (body tidak valid, `device_id` kosong atau >16, `shifts` kosong atau >50), `401`, `403`.

### Validasi (gagal = `rejected`)
`id` UUID; `cashier_id` pengguna toko ini; `opened_at` RFC3339; `0 ≤ opening_cash ≤ 1.000.000.000.000`; `closed_at`/`expected_cash`/`counted_cash` semuanya null atau semuanya terisi (`closed_at ≥ opened_at`, uang `0..batas`); `note` ≤ 200 karakter. `id` yang sudah dimiliki toko lain ditolak (bukan `duplicate`).

### Aturan penyimpanan
`INSERT ... ON CONFLICT (id) DO NOTHING`. Bila tidak ada baris masuk: shift milik toko ini yang **terbuka** dan kiriman ini **menutup** → `UPDATE ... WHERE id AND store_id AND closed_at IS NULL` (`updated`); selain itu `duplicate`.

## GET /api/reports/daily (admin)

**Status: Selesai (tahap 5).** Laporan satu hari dari transaksi **yang sudah masuk server**. Kode: `backend/internal/handlers/report.go`.

**Rentang tanggal (tahap 5d, Selesai):** query `from=YYYY-MM-DD&to=YYYY-MM-DD` (keduanya inklusif; `to` boleh sama dengan `from`). Maksimum **366 hari**; `from` setelah `to`, tanggal tidak valid, atau rentang terlalu panjang → `400` dengan pesan berbahasa Indonesia. Bila hanya `from` atau hanya `to` dikirim, yang lain memakai nilai yang dikirim (satu hari). `date=` tetap didukung sebagai `from=to=date` (kompatibel). Semua angka (ringkasan, `by_payment`, `by_cashier`, `top_products`, `shifts`) dihitung untuk seluruh rentang: `sold_at` dari 00:00 `from` sampai sebelum 00:00 sehari setelah `to` (Asia/Jakarta); `shifts` = shift yang dibuka dalam rentang. Response menambah `from`, `to`, dan `daily`: satu baris **per hari dalam rentang, termasuk hari tanpa transaksi (angka 0)**, urut naik: `{"date","sales_count","total","discount","cost","gross_profit"}`. Field `date` lama tetap ada (= `from`).

Query hari tunggal: `date=YYYY-MM-DD` (opsional; bawaan hari ini). Hari dihitung di zona **Asia/Jakarta** (`sold_at` dari 00:00 sampai sebelum 00:00 berikutnya); zona toko belum bisa diubah di MVP. `400` bila `date` tidak valid.

```json
{
  "date": "2026-12-10", "timezone": "Asia/Jakarta",
  "sales_count": 42, "total": 1250000, "discount": 30000, "cost": 800000, "gross_profit": 450000,
  "by_payment": [{"method": "cash", "count": 30, "amount": 900000}],
  "by_cashier": [{"cashier_id": "uuid", "name": "Sari", "sales_count": 25, "total": 700000}],
  "top_products": [{"product_id": "uuid", "name": "Kopi Susu", "qty": 40, "revenue": 720000}],
  "shifts": [{"id": "uuid", "cashier_name": "Sari", "device_id": "UABY", "opened_at": "...", "closed_at": null,
              "opening_cash": 200000, "expected_cash": null, "counted_cash": null, "difference": null}]
}
```
- `total` = Σ `sales.total` (omzet, sesudah diskon). `cost` = Σ `qty × cost_price` item. **`gross_profit = total − cost`.**
- `by_payment` mengelompokkan `payments` per metode; `count` = jumlah transaksi yang memakai metode itu. `top_products`: 10 teratas menurut `qty`, lalu `revenue`. Hanya transaksi berstatus `completed`.
- `shifts`: shift yang **dibuka** pada hari itu; `difference = counted_cash − expected_cash` (null bila belum ditutup; sejak tahap 11 dikurangi retur tunai, lihat di bawah).
- Hari tanpa transaksi mengembalikan angka 0 dan larik kosong (bukan `null`).

**Retur di laporan harian (tahap 11).** Retur dihitung pada **tanggal retur dibuat** (`sale_returns.created_at`, Asia/Jakarta), bukan tanggal struk asal; `total`, `cost`, dan `gross_profit` tetap angka **penjualan** saja. Field tambahan (selalu ada, 0 bila tidak ada retur):
```json
{"returns_count": 2, "returns_total": 36000, "returns_cost": 12000,
 "net_total": 1214000, "net_profit": 438000,
 "returns_by_payment": [{"method": "cash", "count": 2, "amount": 36000}]}
```
- `returns_total` = Σ nilai retur; `returns_cost` = Σ `qty × cost_price` hanya baris retur yang **masuk stok** (barang rusak tidak mengembalikan harga pokok).
- `net_total = total − returns_total`; `net_profit = gross_profit − returns_total + returns_cost`.
- `daily[]` menambah `returns_total` (nilai retur pada hari itu; `total` tetap penjualan).
- `shifts[]` menambah `cash_refunds` = Σ retur **tunai** yang kas keluarnya dibebankan ke shift itu (`sale_returns.shift_id`). `difference` kini `counted_cash − (expected_cash − cash_refunds)` karena `expected_cash` dihitung perangkat tanpa retur; `expected_cash` tetap angka mentah dari perangkat.

## GET /api/reports/stock (admin)

**Status: Selesai (tahap 5e).** Laporan stok: kondisi stok **saat ini** plus pergerakan (terjual dan barang masuk) pada rentang tanggal. Kode: `backend/internal/handlers/report_stock.go`.

Query: `from=YYYY-MM-DD&to=YYYY-MM-DD` (opsional; bawaan hari ini; aturan validasi, zona Asia/Jakarta, dan batas 366 hari sama dengan `/api/reports/daily`; `400` bila tidak valid). `from`/`to` hanya memengaruhi kolom pergerakan `sold_qty` dan `restock_qty`; kolom `stock` selalu stok server **sekarang** (bukan stok pada tanggal itu).

```json
{
  "from": "2026-12-01", "to": "2026-12-10", "timezone": "Asia/Jakarta", "generated_at": "2026-12-10T05:56:00Z",
  "summary": {"product_count": 120, "total_stock": 3400, "cost_value": 9800000, "sell_value": 13200000, "out_count": 4, "low_count": 9},
  "supplier_returns": {"count": 3, "qty": 14, "total": 420000,
                       "by_resolution": [{"resolution": "credit", "count": 2, "qty": 10, "total": 300000}, {"resolution": "refund", "count": 1, "qty": 4, "total": 120000}]},
  "items": [{"product_id": "uuid", "barcode": "8991234500011", "name": "Indomie Goreng", "category": "Makanan", "unit": "pcs",
             "stock": 3, "min_stock": 5, "cost_price": 3000, "sell_price": 3500, "stock_value": 9000,
             "status": "low", "sold_qty": 40, "restock_qty": 24, "adjustment_qty": -2, "return_qty": 1, "supplier_return_qty": 2}]
}
```
- Hanya produk **aktif dan belum dihapus**. `status`: `out` bila `stock <= 0`, `low` bila `stock <= min_stock` (dan `min_stock > 0`), selain itu `ok`. Urutan: `out`, `low`, `ok`; di dalam status urut nama.
- `stock_value` = `max(stock, 0) × cost_price` (nilai persediaan menurut harga beli; stok minus tidak mengurangi nilai). `summary.cost_value` = Σ `stock_value`; `sell_value` = Σ `max(stock,0) × sell_price`; `total_stock` = Σ `max(stock,0)`.
- `sold_qty` = Σ jumlah keluar `stock_movements` berasalan `sale`; `restock_qty` = Σ jumlah masuk berasalan `restock`, keduanya untuk `created_at` dalam rentang. `created_at` adalah **waktu server menyimpan** pergerakan, jadi penjualan offline dihitung pada hari ia berhasil dikirim, bukan hari transaksi.
- `adjustment_qty` (tahap 10a) = Σ `qty_change` bertanda berasalan `adjustment` (hasil stok opname) pada rentang; negatif berarti stok sistem dikurangi. Ditampilkan sebagai kolom "Penyesuaian".
- `return_qty` (tahap 11) = Σ `qty_change` berasalan `return` pada rentang (barang retur yang dimasukkan kembali ke stok; selalu positif). Tidak mengurangi `sold_qty`.
- `supplier_return_qty` (tahap 21) = Σ jumlah keluar `stock_movements` berasalan `supplier_return` pada rentang (barang yang dikembalikan ke supplier; positif). Ditampilkan sebagai kolom "Retur supplier".
- `supplier_returns` (tahap 21) = ringkasan dokumen retur ke supplier yang **dibuat** pada rentang (`supplier_returns.created_at`, zona Asia/Jakarta): `count` dokumen, `qty` total jumlah barang, `total` nilai (Σ `supplier_returns.total`, rupiah bulat), dan `by_resolution` per jenis penyelesaian (hanya jenis yang ada; urut `refund`, `credit`, `replacement`). Selalu ada (nol bila tidak ada retur). Dihitung dari data toko pada token; tidak bergantung modul `purchasing` (hanya modul `reports.stock`).
- Seluruh produk dikembalikan (tanpa paginasi; batas praktis ribuan baris sama dengan `GET /api/products`).

## Supplier dan PO (tahap 8, modul `purchasing`)

**Status: Selesai (tahap 8).** Semua endpoint di bagian ini: `owner`/`admin`, lewat `TenantGuard`, dan modul **`purchasing`** harus aktif untuk tenant (`403` bila mati). Data per toko (`store_id` dari token). Hanya online; tidak ada sinkron offline. Kode: `backend/internal/handlers/supplier.go` dan `purchase.go`.

### Supplier
Bentuk: `{"id","name","phone","address","note","active","created_at","updated_at"}`.

- `GET /api/suppliers?q=&active=` — `q` mencari di nama (tak peka huruf); `active=true|false` menyaring; urut nama; tanpa paginasi (maks 1000). Supplier yang dihapus tidak ikut.
- `POST /api/suppliers` → `201`. Body: `name`* (≤ 100), `phone` (≤ 30), `address` (≤ 255), `note` (≤ 200), `active` (bawaan `true`). `422` isian tidak valid; `409` nama sudah dipakai supplier lain di toko ini (tak peka huruf).
- `PUT /api/suppliers/{id}` mengganti seluruh isian (field yang tidak dikirim menjadi kosong, `active` bawaan `true`); error sama dengan `POST`; `404` bila tidak ada.
- `DELETE /api/suppliers/{id}` → `204`, **soft delete**. `409` bila masih punya PO berstatus `draft`, `ordered`, atau `partial` ("Selesaikan atau batalkan PO supplier ini lebih dulu."). PO lama tetap menampilkan nama supplier yang sudah dihapus.
- Supplier nonaktif (`active=false`) tidak bisa dipilih untuk PO baru (`422`), tetapi PO lama tetap berjalan.

### Pesanan pembelian (PO)
**Status PO:** `draft` (bisa diubah) → `ordered` (dikirim ke supplier, isi terkunci) → `partial` (sebagian barang sudah diterima) → `received` (selesai). `cancelled` hanya dari `draft` atau `ordered` (belum ada barang diterima). Perpindahan lain ditolak `409` ("Status PO sudah berubah. Muat ulang halaman.").

| Dari | Aksi | Ke |
| --- | --- | --- |
| `draft` | `PUT` (ubah isi) | `draft` |
| `draft` | `/order` | `ordered` |
| `ordered`, `partial` | `/receive` | `partial` bila masih ada sisa, `received` bila semua terpenuhi |
| `partial` | `/close` (sisa tidak akan datang) | `received` |
| `draft`, `ordered` | `/cancel` | `cancelled` |

**Nomor PO** dibuat server: `PO-YYYYMMDD-NNNN` (tanggal Asia/Jakarta, `NNNN` urut per toko per hari), unik per toko.

**Bentuk ringkas (daftar):**
```json
{"id": "uuid", "number": "PO-20261211-0001", "supplier_id": "uuid", "supplier_name": "CV Sumber Jaya",
 "status": "partial", "expected_date": "2026-12-15", "note": "", "total": 540000,
 "item_count": 3, "qty_ordered": 60, "qty_received": 24,
 "created_at": "...", "ordered_at": "...", "completed_at": null}
```
**Bentuk detail** (`GET /{id}`, dan response `POST`/`PUT`/aksi): ringkas + `created_by` (nama) dan
```json
"items": [{"id": "uuid", "product_id": "uuid", "barcode": "8991234500011", "name": "Indomie Goreng", "unit": "pcs",
           "qty_ordered": 24, "qty_received": 12, "unit_cost": 3000, "line_total": 72000}]
```
`name`, `barcode`, `unit` disalin dari produk saat PO dibuat (snapshot, tetap walau produk berubah/dihapus). `total` = Σ `qty_ordered × unit_cost` (dihitung server, tidak dikirim klien).

- `GET /api/purchase-orders?status=&supplier_id=&q=` — `status` salah satu status di atas; `q` mencari nomor PO atau nama supplier; 200 PO terbaru (`created_at` menurun).
- `GET /api/purchase-orders/{id}` — detail; `404` bila tidak ada atau milik toko lain.
- `POST /api/purchase-orders` → `201`, status `draft`. Body: `supplier_id`* (aktif, milik toko ini), `expected_date` (opsional, `YYYY-MM-DD`), `note` (≤ 200), `items`* (1 sampai 200 baris; tiap baris `product_id`*, `qty`* 1..1.000.000, `unit_cost`* 0..1.000.000.000; produk harus milik toko ini dan belum dihapus; **produk tidak boleh kembar**). `422` isian tidak valid (pesan menyebut baris/produk yang salah), `404` supplier tidak ada.
- `PUT /api/purchase-orders/{id}` — hanya `draft`; body sama dengan `POST`; **mengganti seluruh isi** (baris diganti). `409` bila bukan `draft`.
- `POST /api/purchase-orders/{id}/order` — `draft` → `ordered`, mengisi `ordered_at`.
- `POST /api/purchase-orders/{id}/receive` — terima barang. Body: `items`* (minimal 1; tiap baris `item_id`* dan `qty`* ≥ 1 dan ≤ **sisa** `qty_ordered − qty_received`; `item_id` tidak boleh kembar), `note` (opsional, ≤ 200). Dalam **satu transaksi database** dengan baris PO dikunci (`SELECT ... FOR UPDATE`, sehingga klik ganda tidak bisa menerima melebihi sisa): `qty_received` bertambah; untuk tiap baris `products.stock = stock + qty` (atomik), **`cost_price` produk diganti `unit_cost` baris itu** (harga beli terakhir), `updated_at` naik (pull sinkron membawa stok baru), dan satu baris `stock_movements` (`reason = restock`, `qty_change = +qty`, `ref_id` = id PO, `note` = `"PO <nomor>"` ditambah catatan bila ada). Status menjadi `partial` atau `received` (mengisi `completed_at`). `409` bila status bukan `ordered`/`partial`; `422` qty melebihi sisa atau item tidak termasuk PO ini ("Jumlah diterima melebihi sisa pesanan: <nama>, sisa <n>."). Produk yang sudah dihapus setelah PO dibuat tetap menerima stok (soft delete; barisnya ada) agar PO bisa diselesaikan.
- `POST /api/purchase-orders/{id}/close` — hanya `partial`: status `received` meski ada sisa (barang sisa tidak akan datang); `completed_at` terisi. Tidak mengubah stok.
- `POST /api/purchase-orders/{id}/cancel` — hanya `draft`/`ordered`: status `cancelled`. `409` bila sudah ada barang diterima (gunakan `/close`).
- Semua aksi mengembalikan detail PO terbaru. Tidak ada kunci idempotensi; perlindungan klik ganda memakai kunci baris dan pemeriksaan status/sisa di atas, ditambah tombol yang dinonaktifkan selama proses di UI.

## Retur ke supplier (tahap 21, modul `purchasing`)

**Status: Selesai (tahap 21).** Barang dikembalikan **dari toko ke supplier** (rusak, kedaluwarsa, salah kirim). Berbeda dengan retur penjualan (pelanggan ke toko, tahap 11). Memakai modul **`purchasing`** yang sudah ada (tenant tidak perlu mengaktifkan modul baru): `owner`/`admin`, lewat `TenantGuard`, `403` bila modul mati. Data per toko (`store_id` dari token). Hanya online. Kode: `backend/internal/handlers/supplier_return.go`.

**Prinsip.** Satu dokumen retur = **langsung selesai** dan tidak bisa diubah atau dibatalkan (tanpa status draf). Stok berkurang saat dokumen disimpan. Tidak terikat PO tertentu: pilih supplier lalu produk apa saja di toko; nomor PO atau faktur boleh dicatat di `reference`. Tanpa pelacakan utang: jenis penyelesaian dan nilai hanya **catatan** (aplikasi belum punya modul utang). Bila penyelesaiannya tukar barang, barang pengganti dicatat terpisah lewat Barang masuk atau PO.

- `GET /api/supplier-returns?supplier_id=&from=&to=&q=` — daftar terbaru (maks 200), urut `created_at` menurun. `supplier_id` (UUID, `400` bila tidak valid), `from`/`to` (`YYYY-MM-DD`, Asia/Jakarta, opsional) menyaring tanggal retur; `q` mencari nomor retur, nomor referensi, atau nama supplier. Bentuk ringkas:
```json
{"id": "uuid", "number": "RS-20261215-0001", "supplier_id": "uuid", "supplier_name": "PT Sumber Pangan",
 "resolution": "credit", "reference": "PO-20261201-0003", "note": "Dus penyok", "total": 150000,
 "item_count": 2, "qty": 12, "created_by": "Admin", "created_at": "..."}
```
- `GET /api/supplier-returns/{id}` — detail: ringkas + `items`:
```json
"items": [{"id": "uuid", "product_id": "uuid", "barcode": "8991234500011", "name": "Indomie Goreng", "unit": "pcs",
           "qty": 10, "unit_cost": 3000, "line_total": 30000, "reason": "damaged"}]
```
  `404` bila tidak ada atau milik toko lain.
- `POST /api/supplier-returns` → `201`. Body: `id`* (UUID dibuat klien; kunci idempotensi), `supplier_id`*, `resolution`* (`refund` uang kembali | `credit` potong tagihan | `replacement` tukar barang), `reference` (opsional, ≤ 60), `note` (opsional, ≤ 200), `items`* (1 sampai 200 baris; tiap baris `product_id`* tidak boleh kembar, `qty`* bilangan bulat 1 sampai 1.000.000, `reason`* ∈ `damaged` rusak | `expired` kedaluwarsa | `wrong_item` salah kirim | `other` lainnya). Klien **tidak mengirim harga**.
  - **`unit_cost` diambil server** dari `products.cost_price` saat ini (disalin ke baris); `line_total = qty × unit_cost`; `total = Σ line_total`.
  - Dalam **satu transaksi database**: kunci produk (`SELECT ... FOR UPDATE`, urut `id` agar tidak saling tunggu), periksa `qty ≤ stock` (stok tidak boleh menjadi minus akibat retur; `422` "Stok <nama> hanya <n>, tidak bisa diretur <m>."), buat `supplier_returns` dan `supplier_return_items`, `products.stock = stock - qty` (atomik; `updated_at` naik sehingga pull sinkron membawa stok baru), dan satu `stock_movements` per baris (`reason = supplier_return`, `qty_change = -qty`, `ref_id` = id retur, `note` = "Retur <nomor> ke <supplier>"). Dicatat ke log aktivitas (`supplier_return.create`).
  - **Idempoten:** `id` yang sudah ada di toko ini → `200` dengan detail tersimpan (tanpa efek ganda); `id` milik toko lain → `409`.
  - Error: `422` supplier tidak dipilih atau tidak ditemukan (supplier yang dihapus ditolak; **supplier nonaktif boleh**, karena barang bisa baru ketahuan bermasalah sesudah kerja sama berakhir), produk tidak ditemukan atau sudah dihapus, jumlah/alasan/penyelesaian tidak valid, stok kurang, produk kembar.
- **Nomor retur** dibuat server: `RS-YYYYMMDD-NNNN` (tanggal Asia/Jakarta, urut per toko per hari), unik per toko; pembuatan nomor diserialkan per toko dengan kunci advisory database agar dua retur serentak tidak bentrok.

## Barang rusak/kedaluwarsa (tahap 22, modul `inventory.writeoff`)

**Status: Selesai (tahap 22).** Barang rusak atau kedaluwarsa yang ketahuan di lapangan dikeluarkan dari stok sebagai **kerugian**. Alur: **kasir melapor** (offline pun bisa, lewat antrean lalu sinkron), **admin/owner menyetujui atau menolak**; stok baru berkurang saat disetujui. Admin juga bisa mencatat langsung (langsung disetujui). Bila supplier mau menerima barangnya, pakai [Retur ke supplier](#retur-ke-supplier-tahap-21-modul-purchasing) (bukan kerugian). Modul baru `inventory.writeoff` (preset `retail`; tenant lama dinyalakan lewat konsol platform). Data per toko (`store_id` dari token). Kode: `backend/internal/handlers/writeoff.go`.

**`POST /api/sync/writeoffs`** (admin, cashier; modul aktif). Body `{"reports":[{"id","product_id","qty","reason","note","reported_by","reported_at"}]}`, maksimal 100. `id` UUID dari klien (kunci idempoten), `qty` 1 sampai 9999, `reason` ∈ `damaged | expired | other`, `note` ≤ 200, `reported_by` = id pengguna aktif usaha ini, `reported_at` = RFC3339 waktu perangkat. Balasan `{"results":[{"id","status","error"}]}` dengan `status` `created | duplicate | rejected` (pola `POST /api/sync/activity`). `rejected`: produk bukan milik toko atau sudah dihapus, field tidak valid, pengguna tidak dikenal, atau id sudah dipakai toko lain. **Stok tidak berubah** pada langkah ini; laporan berstatus `pending` dan mendapat nomor `WO-YYYYMMDD-NNNN` (per toko per hari, Asia/Jakarta). Audit `writeoff.report`.

**`POST /api/writeoffs`** (admin, online). Body satu laporan seperti di atas (tanpa `reported_by`/`reported_at`: pelapor = pemanggil, waktu = sekarang). Dibuat dan **langsung disetujui** dalam satu transaksi (aturan stok sama dengan `approve`). Idempoten: id sudah ada di toko ini → `200` detail; milik toko lain → `409`. Audit `writeoff.approve`.

**`GET /api/writeoffs?status=&from=&to=&q=`** (admin). `status` ∈ `pending | approved | rejected` (kosong = semua); `from/to` memakai `created_at` (aturan rentang seperti laporan); `q` mencari nomor, nama, atau barcode. Maksimal 200 baris, terbaru dulu. Balasan `{"pending_count": n, "items":[{id, number, product_id, barcode, name, unit, qty, approved_qty, reason, note, status, reported_by, reported_at, decided_by, decided_at, decision_note, unit_cost, loss, created_at}]}`.

**`POST /api/writeoffs/{id}/approve`** (admin) `{"qty"?, "note"?}`. Hanya `pending` (`409` bila sudah diputuskan; muat ulang). `qty` 1 sampai jumlah dilaporkan (bawaan: jumlah dilaporkan). Dalam satu transaksi: kunci produk `FOR UPDATE`; `qty ≤ stock`, kalau tidak `422` "Stok <nama> tinggal <n>. Ubah jumlah atau lakukan stok opname." Lalu `stock = stock - qty` (+ `updated_at`), `stock_movements` (`reason = writeoff`, `qty_change = -qty`, `ref_id` = id laporan, `note` = "Rusak/kedaluwarsa <nomor>"), `approved_qty`, `unit_cost` = `products.cost_price` **saat ini** (dari server), `loss = qty x unit_cost`, `status = approved`. Audit `writeoff.approve`.

**`POST /api/writeoffs/{id}/reject`** (admin) `{"note"}` wajib (1 sampai 200). Hanya `pending`. Audit `writeoff.reject`. Stok tidak berubah.

**Laporan.** `GET /api/reports/stock` menambah `writeoff_qty` per produk (Σ −`qty_change` reason `writeoff` pada rentang) dan blok `writeoffs {count, qty, loss, by_reason:[{reason,count,qty,loss}]}` (laporan **disetujui** pada rentang `decided_at`). `GET /api/reports/daily` menambah `writeoff_count`, `writeoff_loss`, `profit_after_writeoff = net_profit - writeoff_loss`, dan `writeoff_loss` per hari di `daily[]` (menurut tanggal disetujui, Asia/Jakarta). `gross_profit` dan `net_profit` **tidak berubah**.

## Stok opname (tahap 10, modul `inventory.opname`)

**Status: Backend selesai (tahap 10a); UI direncanakan (10b).** Mencocokkan stok fisik dengan stok sistem. Semua endpoint di bagian ini: `owner`/`admin`, lewat `TenantGuard`, dan modul **`inventory.opname`** harus aktif (`403` bila mati). Data per toko (`store_id` dari token). Hanya online; tidak ada sinkron offline. Kode: `backend/internal/handlers/opname.go`.

**Status opname:** `draft` (hitungan bisa ditambah/diubah) → `completed` (stok sudah disesuaikan, terkunci) atau `cancelled` (dibuang, stok tidak berubah). Hanya `draft` yang bisa berpindah; perpindahan dari status lain ditolak `409` ("Status opname sudah berubah. Muat ulang halaman."). **Satu toko hanya boleh punya satu `draft`** pada satu waktu.

**Nomor opname** dibuat server: `OP-YYYYMMDD-NNNN` (tanggal Asia/Jakarta, `NNNN` urut per toko per hari), unik per toko.

**Opname boleh sebagian** (per rak atau kategori): hanya produk yang **dihitung** (ada barisnya) yang disesuaikan; produk lain tidak diubah.

**Bentuk ringkas (daftar):**
```json
{"id": "uuid", "number": "OP-20261211-0001", "status": "draft", "note": "Rak minuman",
 "item_count": 12, "diff_qty": -3, "diff_value": -9000, "short_count": 2, "over_count": 1,
 "created_at": "...", "completed_at": null}
```
`diff_qty` = Σ (`counted_qty − system_qty`) dan `diff_value` = Σ (`counted_qty − system_qty`) × `cost_price`, keduanya bertanda (negatif = barang kurang). `short_count` = jumlah produk yang kurang, `over_count` = yang lebih.

**Bentuk detail** (`GET /{id}`, dan response `POST`/`PUT items`/aksi): ringkas + `created_by` (nama), `completed_by` (nama), dan
```json
"items": [{"product_id": "uuid", "barcode": "8991234500011", "name": "Indomie Goreng", "unit": "pcs",
           "cost_price": 3000, "system_qty": 10, "counted_qty": 8, "diff_qty": -2, "diff_value": -6000, "counted_at": "..."}]
```
`name`, `barcode`, `unit`, `cost_price` disalin dari produk saat produk itu dihitung (snapshot). **`system_qty` adalah `products.stock` pada saat produk itu dihitung** (diambil ulang server setiap kali baris disimpan), bukan saat opname diselesaikan.

- `GET /api/stock-opnames?status=` — `status` salah satu status di atas (opsional); 200 opname terbaru (`created_at` menurun). Hanya bentuk ringkas.
- `POST /api/stock-opnames` → `201`, status `draft`. Body: `note` (opsional, ≤ 200). `409` bila toko sudah punya draf ("Masih ada opname OP-… yang belum selesai. Lanjutkan atau batalkan dulu.").
- `GET /api/stock-opnames/{id}` — detail; `404` bila tidak ada atau milik toko lain.
- `PUT /api/stock-opnames/{id}/items` — hanya `draft`. Body: `lines`* (1 sampai 500 baris; tiap baris `product_id`* dan `counted_qty`* bilangan bulat 0..1.000.000; `product_id` tidak boleh kembar dalam satu permintaan). **Upsert** per produk: baris baru dibuat, baris lama diganti (`system_qty` dan snapshot diambil ulang saat itu). Produk harus milik toko ini dan belum dihapus. `409` bila bukan `draft`; `422` isian tidak valid (pesan menyebut produk yang salah); `404` produk tidak ditemukan. Mengembalikan detail terbaru. Maksimum 2000 baris per opname (`422` bila terlampaui).
- `DELETE /api/stock-opnames/{id}/items/{product_id}` — hanya `draft`; menghapus hitungan satu produk (produk itu tidak lagi disesuaikan). `204`; `404` bila baris tidak ada; `409` bila bukan `draft`.
- `POST /api/stock-opnames/{id}/complete` — hanya `draft`. Dalam **satu transaksi database** dengan baris opname dikunci (`SELECT ... FOR UPDATE`, sehingga klik ganda hanya menerapkan sekali): untuk tiap baris dengan `delta = counted_qty − system_qty ≠ 0`, `products.stock = stock + delta` (atomik, **bukan** `stock = counted_qty`, agar penjualan yang tersinkron di antara waktu hitung dan waktu selesai tidak hilang), `updated_at` produk naik (pull sinkron membawa stok baru ke perangkat), dan satu baris `stock_movements` (`reason = adjustment`, `qty_change = delta`, `ref_id` = id opname, `note` = nomor opname). Baris dengan `delta = 0` tidak menulis pergerakan. Produk yang sudah dihapus setelah dihitung tetap disesuaikan (soft delete). Status menjadi `completed`, mengisi `completed_by` dan `completed_at`. `422` bila opname belum punya baris ("Belum ada produk yang dihitung."); `409` bila bukan `draft`.
- `POST /api/stock-opnames/{id}/cancel` — hanya `draft`: status `cancelled`, stok tidak berubah. `409` bila bukan `draft`.
- Semua aksi mengembalikan detail opname terbaru. Tidak ada kunci idempotensi; perlindungan klik ganda memakai kunci baris dan pemeriksaan status, ditambah tombol yang dinonaktifkan selama proses di UI.

## Retur penjualan (tahap 11, modul `sales.returns`)

**Status: Selesai (tahap 11).** Pengembalian barang per baris dari struk yang **sudah masuk server**. Semua endpoint di bagian ini: `owner`/`admin`, lewat `TenantGuard`, dan modul **`sales.returns`** harus aktif (`403` bila mati). Data per toko (`store_id` dari token). Hanya online; tidak ada sinkron offline, dan struk yang masih `pending`/`failed` di perangkat belum bisa diretur (belum ada di server). Kode: `backend/internal/handlers/returns.go`.

**Prinsip.** Struk asal **tidak diubah** (`sales.status` tetap `completed`); retur adalah dokumen baru yang merujuk struk itu. Satu struk boleh diretur **berkali-kali** sampai jumlah tiap barang habis.

**Nilai retur per baris** (rupiah bulat, mengikuti yang benar-benar dibayar pelanggan): diskon transaksi (`sales.discount`) dibagi ke tiap baris struk sebanding `line_total` (metode sisa terbesar, urut menurun menurut sisa pembagi lalu `id`, sehingga jumlah bagian = diskon persis). `net_amount` baris = `line_total − bagian diskon`. Untuk barang berjumlah `Q`, nilai retur `q` unit setelah `p` unit diretur sebelumnya = `floor(net × (p+q) / Q) − floor(net × p / Q)`. Akibatnya retur semua barang mengembalikan **tepat** `sales.total`, dan pembulatan tidak pernah bocor.

**Bentuk ringkas (daftar):**
```json
{"id": "uuid", "number": "RT-20261211-0001", "sale_id": "uuid", "receipt_no": "UABY-20261211-0007",
 "method": "cash", "total": 18000, "item_count": 2, "qty": 3, "reason": "Salah ukuran",
 "created_by": "Admin", "created_at": "..."}
```
**Bentuk detail** (`GET /api/returns/{id}` dan response `POST`): ringkas + `shift_id` (null bila bukan tunai atau tidak dibebankan ke shift) dan
```json
"items": [{"sale_item_id": "uuid", "product_id": "uuid", "barcode": "8991234500011", "name": "Indomie Goreng",
           "qty": 2, "unit_price": 3500, "amount": 6900, "cost_price": 3000, "restock": true}]
```

- `GET /api/sales?q=&limit=` — mencari struk di server. `q` mencari **nomor struk** (potongan, tak peka huruf); kosong = struk terbaru. `limit` bawaan 30, maks 100. Urut `sold_at` menurun. Item: `{"id","receipt_no","sold_at","total","cashier_name","method","returned_total","fully_returned"}`.
- `GET /api/sales/{id}` — detail struk untuk retur: `{id, receipt_no, sold_at, subtotal, discount, total, cashier_name, method, items:[{id (sale_item_id), product_id, barcode, name, qty, unit_price, line_total, net_amount, returned_qty, remaining_qty}], returns:[ringkas]}`. `404` bila tidak ada atau milik toko lain. `method` = metode bayar dengan jumlah terbesar pada struk (struk dengan beberapa metode tidak dihasilkan UI sekarang; retur mengikuti metode terbesar).
- `POST /api/sales/{id}/returns` → `201`. Body: `id`* (UUID dibuat klien; kunci idempotensi), `lines`* (1 sampai 200 baris; tiap baris `sale_item_id`*, `qty`* ≥ 1 dan ≤ `remaining_qty`, `restock`* true/false; `sale_item_id` tidak boleh kembar), `reason` (opsional, ≤ 200), `shift_id` (opsional, hanya dipakai bila `method = cash`). Dalam **satu transaksi database** dengan baris struk dikunci (`SELECT ... FOR UPDATE`): periksa sisa jumlah, hitung nilai tiap baris dengan rumus di atas, buat `sale_returns` dan `sale_return_items`; untuk baris `restock = true`, `products.stock = stock + qty` (atomik, produk yang sudah dihapus tetap ditambah, `updated_at` naik sehingga pull sinkron membawa stok baru) dan satu `stock_movements` (`reason = return`, `qty_change = +qty`, `ref_id` = id retur, `note` = nomor retur). Baris `restock = false` (rusak) **tidak** mengubah stok dan tidak menulis pergerakan.
  - **Idempoten:** bila `id` sudah ada di toko ini → `200` dengan detail yang tersimpan (tanpa efek ganda); bila `id` dipakai toko lain → `409`.
  - `shift_id`: bila diisi untuk retur tunai harus berupa shift **terbuka** milik toko ini (`422` bila tidak). Kosong = kas keluar tidak dibebankan ke shift mana pun.
  - Error: `404` struk tidak ada; `409` struk bukan `completed`; `422` jumlah melebihi sisa ("Jumlah retur melebihi sisa: <nama>, sisa <n>."), baris tidak termasuk struk, `id`/isian tidak valid.
- `GET /api/returns?from=&to=&q=` — daftar retur terbaru (maks 200), urut `created_at` menurun. `from`/`to` (`YYYY-MM-DD`, Asia/Jakarta, opsional) menyaring tanggal retur; `q` mencari nomor retur atau nomor struk. Mengembalikan bentuk ringkas.
- `GET /api/returns/{id}` — detail; `404` bila tidak ada atau milik toko lain.
- `GET /api/shifts/open` — shift toko ini yang belum ditutup, untuk memilih sumber kas retur tunai: `[{"id","cashier_name","device_id","opened_at"}]` (urut `opened_at` menurun, maks 50).
- **Nomor retur** dibuat server: `RT-YYYYMMDD-NNNN` (tanggal Asia/Jakarta, urut per toko per hari), unik per toko.

## Log aktivitas (tahap 15)
Catatan tindakan sensitif yang dibuat **server** otomatis; tidak ada endpoint untuk menambah, mengubah, atau menghapusnya. Hanya `owner` yang boleh membaca; tanpa modul (fitur inti). Cetak ulang struk (terjadi di perangkat) **tidak** tercatat.

### GET /api/activity-logs
Query (semua opsional): `action` (kunci persis, lihat tabel), `user_id`, `store_id` (hanya toko tenant ini), `from` dan `to` (tanggal `YYYY-MM-DD`, zona waktu Asia/Jakarta, `to` termasuk), `page` (mulai 1), `per_page` (default 50, maks 100). Selalu difilter `tenant_id` dari token. Urutan terbaru dulu (`created_at DESC, id DESC`).

Response `200`:
```json
{"items": [{"id": 12, "created_at": "...", "user_id": "uuid", "user_name": "Sari", "role": "admin", "store_id": 1,
  "action": "product.update", "entity_type": "product", "entity_id": "uuid",
  "summary": "Mengubah produk Kopi Susu: harga jual Rp 18.000 menjadi Rp 20.000."}],
 "total": 134, "page": 1, "per_page": 50, "retention_days": 183}
```
`store_id` bernilai `0` untuk tindakan tingkat usaha (pengguna, sandi). `user_name` diambil dari tabel pengguna saat dibaca. `403` bagi selain owner; `422` bila tanggal atau `per_page` tidak valid.

### Tindakan yang dicatat
| `action` | Kapan | Isi ringkasan |
| --- | --- | --- |
| `auth.password_change` | pengguna mengganti sandi sendiri | tanpa isi sandi; sesi lain dicabut |
| `auth.password_reset` | pengelola platform mengatur ulang sandi pengguna (tahap 23) | nama pengguna, peran, nama pengelola platform; tanpa isi sandi; semua sesi pengguna dicabut |
| `auth.logout_all` | pengguna keluar dari semua perangkat lain | tanpa isi |
| `auth.login` | login berhasil (tahap 17) | alamat IP klien |
| `auth.login_locked` | akun terkunci pembatas login (tahap 17): dicatat **sekali**, pada kegagalan ke-5, bukan tiap kegagalan | alamat IP klien; hanya bila pengguna dikenal |
| `activity.export` | owner mengunduh log sebagai CSV (tahap 18) | jumlah baris |
| `sale.price_below` | transaksi tersinkron memuat baris dengan harga jual di bawah harga produk saat ini (tahap 20); satu catatan per transaksi | nomor struk dan hingga 5 baris "nama (harga struk < harga produk)"; pelaku = pengirim (`synced_by`) |
| `receipt.reprint` | struk dicetak ulang di perangkat (tahap 17) | nomor struk dan waktu cetak menurut perangkat; masuk lewat `POST /api/sync/activity` |
| `user.create`, `user.update` | owner menambah/mengubah pengguna | peran, status aktif, toko, dan "sandi direset" bila sandi diganti |
| `store.update` | admin mengubah profil toko | nama, alamat, catatan kaki |
| `branch.create`, `branch.update` | owner menambah/mengubah toko (cabang) | nama, status aktif |
| `product.create`, `product.update`, `product.delete` | produk | pada ubah: hanya field yang berubah, termasuk harga beli/jual, stok, status |
| `product.import` | impor CSV | jumlah baru dan diperbarui |
| `product.restock` | barang masuk | jumlah, stok sebelum dan sesudah, harga beli |
| `po.order`, `po.receive`, `po.close`, `po.cancel` | status PO | nomor PO; terima: jumlah barang |
| `opname.complete`, `opname.cancel` | opname | nomor OP; selesai: jumlah produk dan selisih |
| `return.create` | retur | nomor retur, struk asal, nilai, jumlah barang |
| `supplier_return.create` | retur ke supplier (tahap 21) | nomor retur, supplier, nilai, jumlah barang, jenis penyelesaian |
| `writeoff.report` | laporan barang rusak/kedaluwarsa dari kasir (tahap 22) | nomor, produk, jumlah, alasan |
| `writeoff.approve` | persetujuan atau pencatatan langsung (tahap 22) | nomor, produk, jumlah disetujui, nilai kerugian |
| `writeoff.reject` | penolakan laporan (tahap 22) | nomor, produk, alasan penolakan |

Pencatatan **best-effort**: bila gagal menulis, tindakan utama tetap berhasil dan galat ditulis ke log server. Pesan ringkasan berbahasa Indonesia dan tidak memuat sandi, hash, atau token.

### POST /api/sync/activity (tahap 17)
Perangkat mengirim peristiwa yang terjadi **tanpa server** (saat ini hanya cetak ulang struk), dengan pola outbox seperti transaksi. Admin dan kasir; fitur inti; `store_id` dari token (perangkat memakai token toko itu).

Body: `{"events": [{"id": "uuid", "type": "receipt.reprint", "at": "2026-12-12T14:03:00+07:00", "user_id": "uuid", "receipt_no": "HM01-20261212-0003"}]}`, 1 sampai 100 peristiwa (`400` bila kosong/terlalu banyak).

Response `200 {"results": [{"id": "...", "status": "created|duplicate|rejected", "error": "..."}]}`, satu per peristiwa:
- `created`: dicatat di log aktivitas (`receipt.reprint`). `duplicate`: `id` sudah pernah diterima (kirim ulang aman, tidak dicatat dua kali). `rejected` + `error`: `type` tidak dikenal, `id` bukan UUID, `at` bukan waktu RFC3339, `receipt_no` kosong atau lebih dari 64 karakter, atau `user_id` bukan pengguna aktif di usaha ini.
- `user_id` adalah pengguna yang sedang masuk di perangkat saat mencetak; boleh berbeda dari pemilik token karena perangkat dipakai bergantian (staf dipercaya, seperti transaksi). Peran pelaku diambil dari database. `created_at` log adalah waktu **server menerima** (tidak bisa dimundurkan klien); waktu cetak menurut perangkat hanya ada di teks ringkasan.
- Struk tidak diperiksa ada di server (bisa saja belum terkirim); log ini informasional.

### GET /api/activity-logs/export (tahap 18)
Owner saja. Filter sama dengan `GET /api/activity-logs` (`action`, `user_id`, `store_id`, `from`, `to`; tanpa `page`/`per_page`). Response `200` `text/csv; charset=utf-8` (diawali BOM agar Excel membaca UTF-8) dengan `Content-Disposition: attachment; filename="log-aktivitas-<dari>-<sampai>.csv"`. Kolom: `Waktu` (WIB, `TTTT-BB-HH JJ:MM`), `Pengguna`, `Peran`, `Toko` (nama toko; "Seluruh usaha" untuk `store_id` 0), `Tindakan` (kunci, mis. `product.update`), `Keterangan`. Urutan terlama dulu. Maksimal **20.000 baris**: bila lebih, `422` "Log terlalu banyak untuk satu unduhan (N baris). Persempit rentang tanggal." (tanpa isi CSV). Sel yang diawali `=`, `+`, `-`, `@` diberi tanda petik di depan agar tidak dibaca sebagai rumus. Setiap unduhan sukses dicatat sebagai `activity.export`.

### Pemangkasan otomatis (tahap 18)
Bukan endpoint. Server menjalankan tugas harian (saat start lalu tiap 24 jam) yang menghapus `activity_logs` dengan `created_at` lebih tua dari `ACTIVITY_RETENTION_DAYS` hari (bawaan **183**, sekitar 6 bulan; `0` menonaktifkan; nilai negatif atau bukan angka menghentikan server saat start dengan pesan jelas). Penghapusan bertahap 5.000 baris per perintah; jumlah yang dihapus ditulis ke log server, bukan ke tabel. Halaman Log aktivitas memberi tahu masa simpan lewat `GET /api/activity-logs` (field baru `retention_days`).
