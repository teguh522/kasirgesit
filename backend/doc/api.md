# API

Basis: `/api`. Semua body JSON UTF-8. Uang berupa bilangan bulat rupiah. Waktu format RFC3339.
Kode sumber: [backend/cmd/server/main.go](../cmd/server/main.go) (routing), [backend/internal/handlers/](../internal/handlers/).

## Konvensi

**Autentikasi:** header `Authorization: Bearer <token>` (JWT dari login). Tanpa/invalid → `401`.

**Peran:** `admin`, `cashier`. Peran tidak cukup → `403`.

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
| 429 | Terlalu banyak percobaan login |
| 500 | Gangguan server |

Body dibatasi 1 MiB dan **menolak field yang tidak dikenal** (`DisallowUnknownFields`).
Semua data dibatasi ke `store_id` dari token; klien tidak pernah mengirim `store_id`.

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
| GET | `/api/users` | admin | Ada |
| POST | `/api/users` | admin | Ada |
| PUT | `/api/users/{id}` | admin | Ada |
| POST | `/api/sync/transactions` | admin, cashier | Direncanakan (tahap 4) |

## Detail

### GET /api/health
`200 {"status":"ok"}`

### POST /api/auth/login
Request: `{"username": "sari", "password": "1234"}` (password admin atau PIN kasir). Username tidak peka huruf besar.
Response `200`: `{"token": "<jwt>", "user": {id, store_id, username, name, role, active, created_at, updated_at}}`.
Error: `401` salah kredensial (pesan sama untuk user tidak ada dan sandi salah), `429` setelah 5 gagal per menit per username+IP.

### GET /api/me
Mengembalikan user dari token. `401` bila user nonaktif/tidak ada.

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
Body: `barcode`*, `name`*, `category`, `unit` (default `pcs`), `cost_price`, `sell_price`, `stock`, `min_stock`, `active`.
`*` wajib. Harga dan stok minimum tidak boleh minus. `409` bila barcode sudah dipakai produk aktif di toko yang sama.

### PUT /api/products/{id} (admin)
**Mengganti seluruh data**: field yang tidak dikirim kembali ke nilai awal (mis. `cost_price` menjadi 0). Validasi sama dengan POST.

### DELETE /api/products/{id} (admin) → 204
Soft delete. Barcode yang sudah dihapus bisa dipakai lagi (unique index hanya untuk baris `deleted_at IS NULL`). `404` bila tidak ada.

### GET /api/users (admin)
Array user toko, urut nama. `password_hash` tidak pernah dikirim.

### POST /api/users (admin) → 201
Body: `username`*, `name`*, `role`* (`admin`|`cashier`), `password`*. Sandi admin minimal 8 karakter, PIN kasir minimal 4.

### PUT /api/users/{id} (admin)
Body sama; `password` kosong = tidak diubah; `active` opsional. `409` bila perubahan membuat toko tanpa admin aktif.

## Rencana: POST /api/sync/transactions (tahap 4)

Belum ada. Rancangan lengkap di [offline-sync.md](offline-sync.md#push-transaksi-tahap-4). Perbarui bagian ini lebih dulu sebelum kode ditulis.
