# Model Data (PostgreSQL)

Kode: [backend/internal/models/models.go](../internal/models/models.go). Skema dibuat otomatis oleh GORM `AutoMigrate` (hanya menambah tabel/kolom/index; **tidak menghapus** kolom). Perubahan yang merusak (hapus/ganti nama kolom) butuh langkah migrasi manual yang dicatat di [changelog.md](changelog.md).

## Aturan umum

- **Uang**: `bigint` rupiah bulat. Tidak ada desimal.
- **ID**: UUID string (`uuid`) untuk `users`, `products`, dan semua data transaksi. `tenants.id` dan `stores.id` integer (`uint`, urut otomatis).
- **Hierarki (tahap 7)**: `tenants` (usaha) → `stores` (toko/cabang) → data operasional. Lihat [Multi-tenant](#multi-tenant-tahap-7).
- **`store_id`** ada di setiap tabel data operasional (produk, penjualan, shift, stok) dan selalu difilter dari token JWT. `store_id` bersifat **unik secara global** (bukan per tenant), jadi satu `store_id` sudah menentukan tenantnya. `tenant_id` hanya ada di tabel tingkat tenant: `stores`, `users`, `tenant_features`, `user_stores` (tidak di tabel transaksi).
- **Waktu**: `created_at`, `updated_at` (GORM). `updated_at` dipakai sinkron; jangan diubah manual.
- **Soft delete** (`deleted_at`) untuk data master yang dirujuk riwayat (produk).

## Tabel yang ada

### stores
| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uint PK | toko Hasna Mart = 1 |
| tenant_id | uint, index, wajib | tenant pemilik toko |
| active | bool, default true | toko nonaktif tidak bisa dipilih saat login |
| name | text, wajib | |
| address | text | |
| footer | text | catatan kaki struk |
| created_at, updated_at | timestamptz | |

### users
| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uuid PK | dibuat di `BeforeCreate` |
| tenant_id | uint, index | tenant pemilik; unique bersama `username` (`idx_user_tenant_username`). Pengguna tidak punya `store_id`: akses toko ada di `user_stores` |
| username | text | disimpan huruf kecil; **unik per tenant** |
| name | text | nama tampilan |
| role | text | `owner` \| `admin` \| `cashier` |
| password_hash | text | bcrypt; **tidak pernah** dikirim ke klien (`json:"-"`) |
| active | bool, default true | nonaktif = tidak bisa login dan token yang ada ditolak |
| token_version | int, default 0 | tahap 16: naik untuk mencabut semua token pengguna ini; token memuat nilainya (`tv`) |
| created_at, updated_at | timestamptz | |

Aturan: harus ada minimal satu **owner** aktif per tenant.

### products
| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uuid PK | |
| store_id | uint, index | |
| barcode | text, wajib | unik per toko **hanya untuk baris yang belum dihapus** (partial unique index `WHERE deleted_at IS NULL`) |
| name | text, index | |
| category | text, index | teks bebas, tetap kolom teks (bukan tabel). Sejak tahap 14 server merapikan: spasi di tepi dibuang, spasi ganda jadi satu, dan bila toko sudah punya kategori yang sama **tanpa membedakan huruf besar/kecil**, ejaan yang sudah ada dipakai ("makanan" menjadi "Makanan") |
| unit | text, default `pcs` | |
| cost_price | bigint, default 0 | harga beli |
| sell_price | bigint, default 0 | harga jual |
| stock | int, default 0 | boleh minus sementara (penjualan offline, lihat [offline-sync.md](offline-sync.md)) |
| min_stock | int, default 0 | batas "stok menipis" |
| active | bool, default true | |
| created_at, updated_at | timestamptz | `updated_at` di-index (pull sinkron) |
| deleted_at | timestamptz, index | soft delete |

## Tabel penjualan (tahap 4: Ada)

Dibuat oleh `AutoMigrate`. Kode: `backend/internal/models/sale.go`. Semua punya `store_id`. Data penjualan **tidak pernah dihapus** (tidak ada soft delete); koreksi dilakukan dengan dokumen baru: retur (tahap 11, tabel `sale_returns`) merujuk struk asal tanpa mengubahnya.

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
| status | text, default `completed` | selalu `completed`; retur tidak mengubahnya (lihat `sale_returns`) |
| sold_at | timestamptz, index | waktu di **perangkat**; dasar laporan harian |
| created_at | timestamptz | waktu diterima server |

`sold_at` berasal dari jam perangkat dan **tidak divalidasi** (jam salah menggeser laporan; `created_at` tetap ada sebagai pembanding).

### sale_items
`id uuid PK`, `sale_id uuid` (FK ke `sales`, hapus berantai), `store_id`, `product_id uuid` (index; tanpa FK karena produk hanya di-soft-delete), `barcode`, `name` (salinan nama saat jual), `qty int`, `unit_price`, `cost_price` (salinan HPP untuk laba), `discount`, `line_total` (bigint).

### payments
`id uuid PK`, `sale_id uuid` (FK, hapus berantai), `store_id`, `method` (`cash` | `qris` | `transfer`), `amount bigint` (bagian dari total yang dialokasikan ke metode ini; bukan uang diterima).

### stock_movements
`id uuid PK`, `store_id`, `product_id uuid` (index), `qty_change int` (negatif = keluar), `reason` (`sale` | `restock` | `adjustment` | `return` | `supplier_return` | `writeoff`), `ref_id uuid` (index; id penjualan bila `reason = sale`; id PO bila `restock` berasal dari penerimaan PO (tahap 8); id opname bila `reason = adjustment` (tahap 10, `note` = nomor opname); id retur bila `reason = return` (tahap 11, `note` = nomor retur, hanya barang yang masuk stok); id laporan bila `reason = writeoff` (tahap 22, `qty_change` negatif, `note` = "Rusak/kedaluwarsa <nomor>"); id retur supplier bila `reason = supplier_return` (tahap 21, `qty_change` negatif, `note` = "Retur <nomor> ke <supplier>"); kosong untuk barang masuk manual), `note` (teks ≤ 200, bawaan kosong; diisi pada `restock`), `created_at`. Kartu stok; **`products.stock` tetap angka utama** (diperbarui bersamaan dengan baris ini dalam satu transaksi database).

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

## Multi-tenant (tahap 7)

Kode: `backend/internal/models/tenant.go`, `backend/internal/tenancy/`. `tenants.max_stores`/`max_users` = 0 berarti tanpa batas; karena GORM mengganti nilai 0 dengan default kolom saat insert, nilai ini selalu disimpan lewat `tenancy.SetLimits`. Batas belum ditegakkan di handler (7b: toko, 7b/7e: pengguna). Keputusan rancangan: satu database bersama, kolom `tenant_id` hanya di tabel tingkat tenant; data operasional tetap per `store_id` (global unik). Alasan: tidak mengubah sekitar 60 query dan semua tabel transaksi; isolasi dijaga oleh token (`sid` hanya diterbitkan bila toko milik `tid`) dan `TenantGuard` ([security.md](security.md#isolasi-tenant-tahap-7)).

### tenants
| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uint PK | Hasna Mart = 1 |
| code | text, wajib | **kode usaha**, huruf kecil `a-z0-9-`, 3-30 karakter, unik; dipakai di form login |
| name | text, wajib | nama usaha |
| business_type | text, wajib | `retail` \| `restaurant` (`restaurant` belum bisa dipilih; presetnya kosong) |
| status | text, default `active` | `active` \| `suspended` |
| max_stores | int, default 1 | batas jumlah toko aktif; 0 = tanpa batas |
| max_users | int, default 5 | batas jumlah pengguna aktif; 0 = tanpa batas |
| plan | text, default kosong | (tahap 24) `""` (tanpa batas) \| `monthly` \| `yearly` |
| subscription_start | text `YYYY-MM-DD`, default kosong | (tahap 24) tanggal mulai langganan, zona Asia/Jakarta |
| subscription_end | text `YYYY-MM-DD`, default kosong | (tahap 24) tanggal berakhir, **inklusif** (hari terakhir masih berlaku); kosong = tanpa batas. Disimpan sebagai teks agar bebas masalah zona waktu; tenant lama tetap kosong |
| created_at, updated_at | timestamptz | |

### user_stores
Akses pengguna ke toko. `user_id uuid`, `store_id uint`, PK gabungan (`user_id`, `store_id`). `owner` tidak memakai tabel ini: ia otomatis mengakses **semua toko aktif** tenantnya. `admin` dan `cashier` hanya toko yang terdaftar di sini (minimal satu). Toko harus satu tenant dengan pengguna.

### tenant_features
Fitur/modul yang **aktif** per tenant: `tenant_id uint`, `feature_key text`, PK gabungan. Diisi dari preset jenis usaha saat tenant dibuat, lalu bisa diubah di konsol platform. Daftar kunci yang sah ada di **kode** (`backend/internal/features`), bukan di database; kunci tak dikenal diabaikan saat dibaca. Fitur inti (kasir, produk, shift, pengaturan, sinkron) tidak disimpan di sini karena selalu aktif. Katalog dan preset: [architecture.md](architecture.md#modul-fitur-per-jenis-usaha).

### platform_users
Pengelola platform Kasirgesit (bukan pengguna tenant). `id uuid`, `username` (unik, huruf kecil), `name`, `password_hash` (bcrypt, `json:"-"`), `active`, `created_at`, `updated_at`. Dibuat dari `PLATFORM_ADMIN_USERNAME`/`PLATFORM_ADMIN_PASSWORD` bila belum ada.

### Tanpa migrasi data lama
Belum ada data produksi, jadi tahap 7 **tidak membawa migrasi dari skema satu-toko**: database dibuat ulang dari nol (`AutoMigrate` membuat semua tabel). Database pengembangan lama harus dibuang dulu (`docker compose down -v`, lalu `up -d db`) karena kolom `users.store_id` lama bersifat wajib dan akan menggagalkan pembuatan pengguna. Tenant pertama (mis. Hasna Mart) dibuat lewat konsol platform (7e) atau `tenancy.CreateTenant`. Bila kelak ada skema yang berubah pada data hidup, tambahkan langkah migrasi manual pada saat itu dan catat di [changelog.md](changelog.md).

## Supplier dan PO (tahap 8: Selesai)

Kode: `backend/internal/models/purchasing.go`. Semua tabel per toko (`store_id`), tanpa `tenant_id`. Dibuat oleh `AutoMigrate`; tidak ada migrasi data.

### suppliers
| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uuid PK | |
| store_id | uint, index, wajib | |
| name | text, wajib | ≤ 100; unik per toko tak peka huruf (diperiksa di handler, `409`) |
| phone, address, note | text | ≤ 30, 255, 200 |
| active | bool, default true | nonaktif tidak bisa dipilih untuk PO baru |
| created_at, updated_at, deleted_at | timestamptz | soft delete (PO lama merujuknya) |

### purchase_orders
| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uuid PK | |
| store_id | uint, index, wajib | |
| number | text, wajib | `PO-YYYYMMDD-NNNN`; indeks unik (`store_id`, `number`) |
| supplier_id | uuid, index, wajib | merujuk `suppliers` (termasuk yang sudah dihapus) |
| status | text, index, wajib | `draft` / `ordered` / `partial` / `received` / `cancelled` |
| expected_date | date, null | perkiraan barang tiba |
| note | text | ≤ 200 |
| total | bigint | Σ `line_total`, dihitung server |
| created_by | uuid | pembuat |
| ordered_at, completed_at | timestamptz, null | `completed_at` terisi saat `received` atau `cancelled` |
| created_at, updated_at | timestamptz | |

### purchase_order_items
| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uuid PK | |
| purchase_order_id | uuid, index, wajib | |
| product_id | uuid, index, wajib | tanpa produk ganda dalam satu PO |
| barcode, name, unit | text | snapshot dari produk saat PO dibuat |
| qty_ordered | int, wajib | 1..1.000.000 |
| qty_received | int, default 0 | 0..`qty_ordered`; bertambah lewat `/receive` |
| unit_cost | bigint, wajib | harga beli per satuan (rupiah, ≤ 1.000.000.000) |
| line_total | bigint | `qty_ordered × unit_cost` |

Penerimaan barang **tidak** punya tabel sendiri: tiap penerimaan menjadi baris `stock_movements` (`reason = restock`, `ref_id` = id PO, `note` memuat nomor PO) sehingga ikut laporan stok ("Masuk") dan kartu stok tanpa jalur baru. (`ref_id` kini juga bisa berisi id PO untuk `restock`.)

## Stok opname (tahap 10a: Ada)

Kode: `backend/internal/models/opname.go`. Semua tabel per toko (`store_id`), tanpa `tenant_id`. Dibuat oleh `AutoMigrate`; tidak ada migrasi data. Aturan lengkap: [api.md](api.md#stok-opname-tahap-10-modul-inventoryopname).

### stock_opnames
| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uuid PK | |
| store_id | uint, index, wajib | unik bersama `number` |
| number | text, wajib | `OP-YYYYMMDD-NNNN`, unik per toko |
| status | text, index, wajib | `draft` \| `completed` \| `cancelled` |
| note | text ≤ 200 | bawaan kosong |
| created_by | uuid | pengguna yang membuat |
| completed_by | uuid, null | pengguna yang menyelesaikan |
| completed_at | timestamptz, null | |
| created_at, updated_at | timestamptz | |

Satu toko hanya boleh punya **satu** baris `draft` (ditegakkan di handler di dalam transaksi, dengan kunci pada baris toko; bukan indeks database).

### stock_opname_items
| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uuid PK | |
| opname_id | uuid, index, wajib | unik bersama `product_id` (satu produk satu baris per opname) |
| product_id | uuid, wajib | |
| barcode, name, unit | text | snapshot dari produk saat dihitung |
| cost_price | bigint | harga beli saat dihitung (untuk nilai selisih) |
| system_qty | int | `products.stock` saat produk dihitung (snapshot) |
| counted_qty | int, wajib | stok fisik, 0..1.000.000 |
| counted_at | timestamptz | waktu baris terakhir disimpan |

Selisih (`counted_qty − system_qty`) dan nilainya **tidak disimpan**, dihitung saat ditampilkan dan saat `complete`. Penyesuaian yang berlaku tercatat di `stock_movements` (`reason = adjustment`, `ref_id` = id opname), sehingga ikut kartu stok dan kolom "Penyesuaian" pada laporan stok.

## Log aktivitas (tahap 15)

### activity_logs
Hanya ditambah, tidak pernah diubah atau dihapus oleh aplikasi.

| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uint PK | |
| tenant_id | uint, index | dari token; indeks gabungan dengan `created_at` |
| store_id | uint, index | toko aktif di token; `0` untuk tindakan tingkat usaha |
| user_id | uuid, index | pelaku (dari token) |
| role | text | peran pelaku saat itu |
| action | text, index | kunci tindakan, lihat [api.md](api.md#log-aktivitas-tahap-15) |
| entity_type, entity_id | text | objek yang diubah (mis. `product`, uuid) |
| summary | text | kalimat Indonesia untuk dibaca owner |
| client_id | uuid, unique, boleh kosong | tahap 17: id peristiwa dari perangkat (`receipt.reprint`) agar kirim ulang tidak dicatat dua kali |
| created_at | timestamptz, index | |

**Pemangkasan otomatis (tahap 18):** server menghapus catatan yang lebih tua dari `ACTIVITY_RETENTION_DAYS` (bawaan 183 hari, sekitar 6 bulan; `0` = tidak pernah dihapus) satu kali sehari, bertahap 5.000 baris per putaran. Arsip lebih lama: owner mengunduh CSV sebelum catatan terhapus.

## Retur penjualan (tahap 11: Ada)

Kode: `backend/internal/models/returns.go`. Semua tabel per toko (`store_id`), tanpa `tenant_id`. Dibuat oleh `AutoMigrate`; tidak ada migrasi data. Aturan lengkap dan rumus nilai: [api.md](api.md#retur-penjualan-tahap-11-modul-salesreturns).

### sale_returns
| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uuid PK | dibuat di klien (kunci idempotensi) |
| store_id | uint, index, wajib | unik bersama `number` |
| number | text, wajib | `RT-YYYYMMDD-NNNN`, unik per toko |
| sale_id | uuid, index, wajib | struk asal (tanpa FK; penjualan tidak pernah dihapus) |
| receipt_no | text | salinan nomor struk (memudahkan daftar) |
| method | text, wajib | `cash` \| `qris` \| `transfer`; metode bayar asal (terbesar) |
| total | bigint, wajib | Σ `amount` baris; rupiah bulat |
| reason | text ≤ 200 | bawaan kosong |
| shift_id | uuid, null | shift yang kasnya keluar; hanya untuk `cash` |
| created_by | uuid | admin/owner yang memproses |
| created_at | timestamptz, index | tanggal retur untuk laporan (Asia/Jakarta) |

### sale_return_items
| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uuid PK | |
| return_id | uuid, index, wajib | |
| store_id | uint, index | |
| sale_item_id | uuid, index, wajib | baris struk asal |
| product_id | uuid | |
| barcode, name | text | salinan dari baris struk |
| qty | int, wajib | 1..sisa; Σ per `sale_item_id` ≤ `sale_items.qty` |
| unit_price | bigint | harga satuan struk asal (informasi) |
| cost_price | bigint | harga pokok struk asal (untuk laba) |
| amount | bigint | nilai retur baris (rumus di api.md) |
| restock | bool | true = stok bertambah dan harga pokok kembali; false = rusak |

Jumlah yang sudah diretur per baris struk **tidak disimpan**: dihitung `SUM(sale_return_items.qty)` per `sale_item_id` (di dalam transaksi dengan baris struk dikunci).

## Retur ke supplier (tahap 21: Selesai)

Kode: `backend/internal/models/supplier_return.go`. Tabel per toko (`store_id`), tanpa `tenant_id`. Dibuat oleh `AutoMigrate`; tidak ada migrasi data. Aturan lengkap: [api.md](api.md#retur-ke-supplier-tahap-21-modul-purchasing).

### supplier_returns
| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uuid PK | dibuat di klien (kunci idempotensi) |
| store_id | uint, index, wajib | unik bersama `number` |
| number | text, wajib | `RS-YYYYMMDD-NNNN`, unik per toko |
| supplier_id | uuid, index, wajib | tanpa FK (supplier hanya di-soft-delete) |
| resolution | text, wajib | `refund` \| `credit` \| `replacement` |
| reference | text ≤ 60 | nomor PO atau faktur (catatan bebas); bawaan kosong |
| note | text ≤ 200 | bawaan kosong |
| total | bigint, wajib | Σ `line_total`; rupiah bulat |
| created_by | uuid | admin/owner yang mencatat |
| created_at | timestamptz, index | tanggal retur untuk daftar (Asia/Jakarta) |

### supplier_return_items
| Kolom | Tipe | Catatan |
| --- | --- | --- |
| id | uuid PK | |
| return_id | uuid, index, wajib | |
| product_id | uuid, index, wajib | tanpa FK |
| barcode, name, unit | text | salinan dari produk saat retur |
| qty | int, wajib | 1..1.000.000 dan ≤ stok saat retur |
| unit_cost | bigint, wajib | `products.cost_price` saat retur (dari server) |
| line_total | bigint, wajib | `qty × unit_cost` |
| reason | text, wajib | `damaged` \| `expired` \| `wrong_item` \| `other` |

Dokumen retur supplier tidak pernah diubah atau dihapus setelah dibuat.

## Barang rusak/kedaluwarsa (tahap 22: Selesai)
Kode: `backend/internal/models/writeoff.go`. Tabel per toko (`store_id`), tanpa `tenant_id`. Dibuat oleh `AutoMigrate`; tanpa migrasi data. Aturan: [api.md](api.md#barang-rusakkedaluwarsa-tahap-22-modul-inventorywriteoff).

### stock_writeoffs
`id uuid PK` (dibuat klien), `store_id` (index; unik bersama `number`), `number` (`WO-YYYYMMDD-NNNN`), `product_id uuid`, salinan `barcode`, `name`, `unit`, `qty int` (dilaporkan), `approved_qty int` (null sebelum disetujui), `reason` (`damaged` | `expired` | `other`), `note` (≤ 200), `status` (`pending` | `approved` | `rejected`, index), `reported_by uuid`, `reported_at` (waktu perangkat), `decided_by uuid` (null), `decided_at` (null, index), `decision_note` (≤ 200), `unit_cost int64` dan `loss int64` (0 sebelum disetujui; `unit_cost` = `products.cost_price` saat disetujui, `loss = approved_qty x unit_cost`), `created_at` (waktu server menerima, index). Stok berubah **hanya** saat `approved` (lewat `stock_movements` `writeoff`).
