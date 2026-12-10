# Model Data (PostgreSQL)

Kode: [backend/internal/models/models.go](../internal/models/models.go). Skema dibuat otomatis oleh GORM `AutoMigrate` (hanya menambah tabel/kolom/index; **tidak menghapus** kolom). Perubahan yang merusak (hapus/ganti nama kolom) butuh langkah migrasi manual yang dicatat di [changelog.md](changelog.md).

## Aturan umum

- **Uang**: `bigint` rupiah bulat. Tidak ada desimal.
- **ID**: UUID string (`uuid`) untuk `users`, `products`, dan semua data transaksi. `stores.id` integer (MVP: 1).
- **`store_id`** ada di setiap tabel data dan selalu difilter dari token JWT.
- **Waktu**: `created_at`, `updated_at` (GORM). `updated_at` dipakai sinkron; jangan diubah manual.
- **Soft delete** (`deleted_at`) untuk data master yang dirujuk riwayat (produk).

## Tabel yang ada

### stores
| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uint PK | MVP: 1 (`database.DefaultStoreID`) |
| name | text, wajib | dari `STORE_NAME` saat seed pertama |
| address | text | |
| footer | text | catatan kaki struk |
| created_at, updated_at | timestamptz | |

### users
| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uuid PK | dibuat di `BeforeCreate` |
| store_id | uint, index | unique bersama `username` |
| username | text | disimpan huruf kecil; unik per toko |
| name | text | nama tampilan |
| role | text | `admin` \| `cashier` |
| password_hash | text | bcrypt; **tidak pernah** dikirim ke klien (`json:"-"`) |
| active | bool, default true | nonaktif = tidak bisa login |
| created_at, updated_at | timestamptz | |

Aturan: harus ada minimal satu admin aktif per toko.

### products
| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uuid PK | |
| store_id | uint, index | |
| barcode | text, wajib | unik per toko **hanya untuk baris yang belum dihapus** (partial unique index `WHERE deleted_at IS NULL`) |
| name | text, index | |
| category | text, index | teks bebas (belum tabel sendiri) |
| unit | text, default `pcs` | |
| cost_price | bigint, default 0 | harga beli |
| sell_price | bigint, default 0 | harga jual |
| stock | int, default 0 | boleh minus sementara (penjualan offline, lihat [offline-sync.md](offline-sync.md)) |
| min_stock | int, default 0 | batas "stok menipis" |
| active | bool, default true | |
| created_at, updated_at | timestamptz | `updated_at` di-index (pull sinkron) |
| deleted_at | timestamptz, index | soft delete |

## Tabel direncanakan (tahap 3 sampai 5)

Rancangan; **ubah dokumen ini dulu** bila ada perubahan sebelum kode ditulis. Semua punya `store_id`.

### sales (tahap 4)
Bentuk yang sama sudah dipakai untuk transaksi **lokal** di IndexedDB sejak tahap 3 (lihat [offline-sync.md](offline-sync.md#transaksi-lokal-tahap-3)); server hanya menerima dan menyimpannya. `device_id` di server = kode perangkat (`device.code`) dari klien.

| Kolom | Catatan |
| --- | --- |
| id uuid PK | dibuat di **client** (idempotensi) |
| receipt_no text | `KODEPERANGKAT-YYYYMMDD-0001`, unik per toko |
| device_id text | perangkat pembuat |
| cashier_id uuid | user kasir |
| shift_id uuid, null | |
| subtotal, discount, total bigint | `total = subtotal - discount` |
| paid, change bigint | tunai: `change = paid - total` |
| status text | `completed` (void/retur: tahap lanjut) |
| sold_at timestamptz | waktu di perangkat; `created_at` = waktu diterima server |

### sale_items
`id`, `sale_id`, `product_id`, `name` (salinan nama saat jual), `barcode`, `qty int`, `unit_price bigint`, `cost_price bigint` (salinan HPP untuk laba), `discount bigint`, `line_total bigint`.
Nama/harga disalin supaya riwayat tidak berubah saat produk diedit.

### payments
`id`, `sale_id`, `method` (`cash` \| `qris` \| `transfer`), `amount bigint`.

### stock_movements
`id`, `product_id`, `qty_change int` (negatif = keluar), `reason` (`sale` \| `restock` \| `adjustment`), `ref_id` (id sale), `created_at`. Dipakai sebagai kartu stok; `products.stock` adalah hasil jumlahnya.

### shifts (tahap 5)
`id`, `cashier_id`, `opened_at`, `closed_at null`, `opening_cash bigint`, `closing_cash bigint null`, `expected_cash bigint null`, `note`.
