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
| POST | `/api/sync/transactions` | admin, cashier | Ada (tahap 4) |
| POST | `/api/sync/shifts` | admin, cashier | Ada (tahap 5) |
| GET | `/api/reports/daily` | admin | Ada (tahap 5; rentang tanggal: tahap 5d) |
| GET | `/api/reports/stock` | admin | Ada (tahap 5e) |
| POST | `/api/products/{id}/restock` | admin | Ada (tahap 5b) |
| POST | `/api/products/import` | admin | Ada (tahap 5b) |

## Detail

### GET /api/health
`200 {"status":"ok"}` bila server dan database sehat; `503 {"error":"Database tidak dapat dihubungi."}` bila database tidak menjawab (batas 2 detik). Dipakai healthcheck Docker.

### Jalur yang tidak dikenal
`/api/*` yang tidak ada (atau metode HTTP yang tidak didukung): `404 {"error":"Alamat API tidak ditemukan."}`. Jalur lain dilayani frontend tertanam (lihat [deployment.md](deployment.md)).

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

### GET /api/users (admin)
Array user toko, urut nama. `password_hash` tidak pernah dikirim.

### POST /api/users (admin) → 201
Body: `username`*, `name`*, `role`* (`admin`|`cashier`), `password`*. Sandi admin minimal 8 karakter, PIN kasir minimal 4.

### PUT /api/users/{id} (admin)
Body sama; `password` kosong = tidak diubah; `active` opsional. `409` bila perubahan membuat toko tanpa admin aktif.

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
4. `items`: 1–200 baris. Tiap baris: `product_id` ada di toko ini (produk yang sudah dihapus tetap dikenali), `qty` 1–9999, `unit_price` dan `cost_price` ≥ 0, `name` tidak kosong, `0 ≤ discount ≤ qty × unit_price`, `line_total = qty × unit_price − discount`.
5. `subtotal = Σ line_total`; `0 ≤ discount ≤ subtotal`; `total = subtotal − discount`.
6. `payments`: 1–3 baris, `method` ∈ `cash`|`qris`|`transfer`, `amount ≥ 0`, `Σ amount = total`.
7. `paid ≥ total` dan `change = paid − total`. Bila tidak ada pembayaran `cash`: `paid = total` dan `change = 0`.
8. Semua nilai uang ≤ 1.000.000.000.000.
9. `receipt_no` belum dipakai transaksi lain di toko ini (`"Nomor struk sudah dipakai transaksi lain."`).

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
- `shifts`: shift yang **dibuka** pada hari itu; `difference = counted_cash − expected_cash` (null bila belum ditutup).
- Hari tanpa transaksi mengembalikan angka 0 dan larik kosong (bukan `null`).

## GET /api/reports/stock (admin)

**Status: Selesai (tahap 5e).** Laporan stok: kondisi stok **saat ini** plus pergerakan (terjual dan barang masuk) pada rentang tanggal. Kode: `backend/internal/handlers/report_stock.go`.

Query: `from=YYYY-MM-DD&to=YYYY-MM-DD` (opsional; bawaan hari ini; aturan validasi, zona Asia/Jakarta, dan batas 366 hari sama dengan `/api/reports/daily`; `400` bila tidak valid). `from`/`to` hanya memengaruhi kolom pergerakan `sold_qty` dan `restock_qty`; kolom `stock` selalu stok server **sekarang** (bukan stok pada tanggal itu).

```json
{
  "from": "2026-12-01", "to": "2026-12-10", "timezone": "Asia/Jakarta", "generated_at": "2026-12-10T05:56:00Z",
  "summary": {"product_count": 120, "total_stock": 3400, "cost_value": 9800000, "sell_value": 13200000, "out_count": 4, "low_count": 9},
  "items": [{"product_id": "uuid", "barcode": "8991234500011", "name": "Indomie Goreng", "category": "Makanan", "unit": "pcs",
             "stock": 3, "min_stock": 5, "cost_price": 3000, "sell_price": 3500, "stock_value": 9000,
             "status": "low", "sold_qty": 40, "restock_qty": 24}]
}
```
- Hanya produk **aktif dan belum dihapus**. `status`: `out` bila `stock <= 0`, `low` bila `stock <= min_stock` (dan `min_stock > 0`), selain itu `ok`. Urutan: `out`, `low`, `ok`; di dalam status urut nama.
- `stock_value` = `max(stock, 0) × cost_price` (nilai persediaan menurut harga beli; stok minus tidak mengurangi nilai). `summary.cost_value` = Σ `stock_value`; `sell_value` = Σ `max(stock,0) × sell_price`; `total_stock` = Σ `max(stock,0)`.
- `sold_qty` = Σ jumlah keluar `stock_movements` berasalan `sale`; `restock_qty` = Σ jumlah masuk berasalan `restock`, keduanya untuk `created_at` dalam rentang. `created_at` adalah **waktu server menyimpan** pergerakan, jadi penjualan offline dihitung pada hari ia berhasil dikirim, bukan hari transaksi.
- Seluruh produk dikembalikan (tanpa paginasi; batas praktis ribuan baris sama dengan `GET /api/products`).
