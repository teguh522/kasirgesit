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

## Tabel penjualan (tahap 4: Ada)

Dibuat oleh `AutoMigrate`. Kode: `backend/internal/models/sale.go`. Semua punya `store_id`. Data penjualan **tidak pernah dihapus** (tidak ada soft delete); koreksi dilakukan dengan transaksi baru (void/retur: setelah MVP).

Bentuk yang sama dipakai untuk transaksi **lokal** di IndexedDB (lihat [offline-sync.md](offline-sync.md#transaksi-lokal-tahap-3)); server hanya menerima dan menyimpannya. `device_id` di server = kode perangkat (`device.code`) dari klien.

### sales
| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uuid PK | dibuat di **client** (kunci idempotensi) |
| store_id | uint, index | |
| receipt_no | text | **unik per toko** (unique index `store_id, receipt_no`) |
| device_id | text | kode perangkat pembuat |
| cashier_id | uuid, index | pengguna kasir yang berjualan |
| synced_by | uuid | pengguna yang mengirim (audit) |
| shift_id | uuid, null | shift pembuat transaksi (tahap 5); null untuk transaksi lama sebelum tahap 5. Bila terisi, harus ada di `shifts` toko yang sama |
| subtotal, discount, total | bigint | `total = subtotal - discount` |
| paid, change | bigint | `change = paid - total` |
| status | text, default `completed` | void/retur: setelah MVP |
| sold_at | timestamptz, index | waktu di **perangkat**; dasar laporan harian |
| created_at | timestamptz | waktu diterima server |

`sold_at` berasal dari jam perangkat dan **tidak divalidasi** (jam salah menggeser laporan; `created_at` tetap ada sebagai pembanding).

### sale_items
`id uuid PK`, `sale_id uuid` (FK ke `sales`, hapus berantai), `store_id`, `product_id uuid` (index; tanpa FK karena produk hanya di-soft-delete), `barcode`, `name` (salinan nama saat jual), `qty int`, `unit_price`, `cost_price` (salinan HPP untuk laba), `discount`, `line_total` (bigint).

### payments
`id uuid PK`, `sale_id uuid` (FK, hapus berantai), `store_id`, `method` (`cash` | `qris` | `transfer`), `amount bigint` (bagian dari total yang dialokasikan ke metode ini; bukan uang diterima).

### stock_movements
`id uuid PK`, `store_id`, `product_id uuid` (index), `qty_change int` (negatif = keluar), `reason` (`sale` | `restock` | `adjustment`), `ref_id uuid` (index; id penjualan bila `reason = sale`, kosong untuk `restock`), `note` (teks ≤ 200, bawaan kosong; diisi pada `restock`), `created_at`. Kartu stok; **`products.stock` tetap angka utama** (diperbarui bersamaan dengan baris ini dalam satu transaksi database).

## Tabel shift (tahap 5: Ada)

### shifts
Dibuat di **perangkat** (offline) lalu dikirim; satu baris per shift. Model: `backend/internal/models/shift.go`.

| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uuid PK | dibuat di client (idempotensi) |
| store_id | uint, index | |
| device_id | text | kode perangkat |
| cashier_id | uuid, index | pengguna yang **membuka** shift |
| opened_at | timestamptz, index | waktu perangkat |
| closed_at | timestamptz, null | null = shift masih terbuka |
| opening_cash | bigint | modal awal (rupiah) |
| expected_cash | bigint, null | kas seharusnya saat tutup = modal + total pembayaran `cash` pada shift (dihitung klien) |
| counted_cash | bigint, null | uang fisik yang dihitung saat tutup |
| note | text ≤ 200 | catatan penutupan (mis. alasan selisih) |
| synced_by | uuid | pengirim terakhir |
| created_at, updated_at | timestamptz | |

Selisih kas = `counted_cash − expected_cash` (dihitung saat ditampilkan, tidak disimpan). `closed_at`, `expected_cash`, `counted_cash` terisi bersamaan atau kosong bersamaan. Shift yang sudah tertutup **tidak bisa diubah lagi**. Satu toko boleh punya banyak shift terbuka (satu per perangkat); tidak ada batas di server.
