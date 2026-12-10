# Offline dan Sinkronisasi

Tujuan: kasir tetap bisa **membuka aplikasi, login, melihat produk, dan berjualan** saat internet mati. Data dikirim ke server saat internet kembali.

Kode: [frontend/src/db/db.ts](../../frontend/src/db/db.ts), [frontend/src/sync/](../../frontend/src/sync/), [frontend/src/lib/auth.tsx](../../frontend/src/lib/auth.tsx), [frontend/src/lib/localAuth.ts](../../frontend/src/lib/localAuth.ts), konfigurasi PWA di [frontend/vite.config.ts](../../frontend/vite.config.ts).

## Lapisan offline

| Lapisan | Mekanisme | Status |
| --- | --- | --- |
| Aplikasi (HTML/JS/CSS/font) | Service worker Workbox, precache seluruh build, `navigateFallback: /index.html` (kecuali `/api/*`) | Ada |
| Data produk | IndexedDB (Dexie), ditarik dari server | Ada |
| Login | Hash PBKDF2 kredensial di IndexedDB | Ada |
| Transaksi | Outbox di IndexedDB | Tahap 3 (ditulis lokal), tahap 4 (dikirim) |

Service worker **hanya aktif pada build** (`npm run build && npm run preview`), tidak pada `npm run dev`. `registerType: autoUpdate`.

## Skema IndexedDB (Dexie)

Database `kasirgesit`. Versi 1 (tahap 2) dan versi 2 (tahap 3).

| Store | Kunci/index | Isi |
| --- | --- | --- |
| `products` | `id`, index `barcode`, `name`, `category`, `updated_at` | salinan produk (tanpa `deleted_at`) |
| `credentials` | `username` | `{salt, hash, iterations, user}` hash PBKDF2-SHA256 210.000 iterasi; **bukan** sandi |
| `meta` | `key` | `products.lastSync` (updated_at terbaru yang diterima), `store.profile` (JSON profil toko), `device.code` (kode perangkat, tahap 3), `receipt.counter.YYYYMMDD` (urutan struk per hari, tahap 3) |
| `sales` (v2) | `id`, index `receipt_no`, `sold_at`, `sync_status` | transaksi selesai di perangkat ini (lihat bawah) |
| `heldOrders` (v2) | `id`, index `held_at` | pesanan yang ditahan |

**Aturan mengubah skema:** jangan edit `version(1)`. Tambah `version(2).stores({...})` (+ `upgrade` bila perlu), dan catat di [changelog.md](changelog.md).

Penyimpanan lain di `localStorage`: `kg.token` (JWT), `kg.user` (data user sesi), `kg.theme` (`light`|`dark`), `kg.paper` (lebar kertas struk `58`|`80`, per perangkat).

## Pull produk (ada)

`pullProducts()` di [sync/products.ts](../../frontend/src/sync/products.ts):

1. Baca `products.lastSync` dari `meta`.
2. `GET /api/products?since=<lastSync>` (tanpa `since` pada sinkron pertama).
3. Dalam satu transaksi Dexie: hapus produk yang `deleted_at`-nya terisi, `bulkPut` sisanya, simpan `lastSync` = `updated_at` baris terakhir.
4. Ulangi bila server mengembalikan 5000 baris (batas per permintaan).

`lastSync` diambil dari `updated_at` **data server**, bukan jam perangkat, sehingga aman dari jam perangkat yang salah.

Pemicu (`SyncProvider`): saat online dan sudah login dengan token, tiap 60 detik, saat kembali online, dan tombol sinkron manual. Ikut menarik `GET /api/store`.

Keterbatasan yang diketahui: bila >5000 baris punya `updated_at` identik persis di batas halaman, sebagian bisa terlewat sampai perubahan berikutnya. Tidak relevan untuk skala toko ini.

## Login offline (ada)

1. Login online sukses → token + user disimpan, hash PBKDF2 sandi/PIN disimpan di `credentials`.
2. Saat offline (`fetch` gagal, bukan balasan server) → sandi/PIN diverifikasi terhadap hash lokal. Berhasil: sesi lokal **tanpa token**.
3. Tanpa token, `needsOnlineLogin = true`: sinkron dinonaktifkan dan banner meminta keluar lalu masuk lagi saat online.
4. Akun yang belum pernah login online di perangkat itu ditolak.

Verifikasi lokal hanya membuka data di perangkat itu; tidak memberi akses ke server. Pertimbangan keamanan: [security.md](security.md).

Token JWT berlaku 12 jam. Saat online dan server menjawab `401` pada permintaan bertoken, pengguna dikembalikan ke layar login (data lokal tetap).

## Transaksi lokal (tahap 3)

**Status: Selesai** (2026-12-10). Kode: [db/sales.ts](../../frontend/src/db/sales.ts), [db/stock.ts](../../frontend/src/db/stock.ts), [lib/cart.ts](../../frontend/src/lib/cart.ts).

### Bentuk record `sales`
```json
{
  "id": "uuid (crypto.randomUUID)", "receipt_no": "K7QM-20261210-0001", "device_code": "K7QM",
  "cashier_id": "uuid", "cashier_name": "Sari", "shift_id": null,
  "sold_at": "2026-12-10T09:30:00+07:00",
  "subtotal": 52000, "discount": 2000, "total": 50000, "paid": 100000, "change": 50000,
  "items": [{"product_id": "uuid", "barcode": "...", "name": "...", "qty": 2, "unit_price": 18000, "cost_price": 0, "discount": 0, "line_total": 36000}],
  "payments": [{"method": "cash", "amount": 50000}],
  "sync_status": "pending"
}
```
- Nama, harga jual, dan harga beli **disalin** dari produk saat transaksi, supaya riwayat tidak berubah bila produk diedit.
- `total = subtotal - discount`. Diskon (rupiah, per transaksi) tidak boleh melebihi subtotal.
- `method`: `cash` | `qris` | `transfer`; satu pembayaran per transaksi (split payment ditunda). `payments[].amount` = **total transaksi** yang dialokasikan ke metode itu (bukan uang yang diterima); uang yang diterima ada di `paid`, kembaliannya di `change`. `qris`/`transfer`: `paid = total`, `change = 0`, kasir menandai lunas. `cash`: `paid >= total`, `change = paid - total`.
- `sync_status`: `pending` (belum dikirim). Tahap 4 menambah `synced` dan `failed`.
- `shift_id` selalu `null` sampai tahap 5.

### Menyimpan transaksi
Satu transaksi Dexie `rw` atas `sales`, `products`, `meta`: (1) naikkan `receipt.counter.<tanggal>`, (2) tulis `sales`, (3) kurangi `products.stock` lokal tiap item. Gagal di tengah = tidak ada yang tersimpan.

### Nomor struk dan kode perangkat
`receipt_no` = `<device.code>-<YYYYMMDD>-<urutan 4 digit>`. Tanggal memakai jam perangkat (zona waktu perangkat). `device.code` = 4 karakter acak dari `ABCDEFGHJKLMNPQRSTUVWXYZ23456789` dibuat sekali per perangkat dan disimpan di `meta`. Urutan naik per perangkat per hari sehingga unik antar perangkat.

### Stok lokal sebelum terkirim
Stok yang tampil di perangkat = **stok server dikurangi jumlah item pada transaksi `pending`**. Konsekuensinya:
- Menjual mengurangi `products.stock` lokal langsung.
- Pull produk dan penyimpanan produk oleh admin harus memakai `applyPendingStock()` ([db/stock.ts](../../frontend/src/db/stock.ts); pembacaan transaksi pending: `loadPendingMap()` di [db/sales.ts](../../frontend/src/db/sales.ts)) agar stok server yang baru diterima tidak membatalkan pengurangan lokal.
- Tahap 4: setelah transaksi berstatus `synced`, ia tidak lagi dikurangkan, dan pull berikutnya membawa stok server yang sudah berkurang. **Tandai `synced` lebih dulu, baru pull.**

### Penjualan saat stok tercatat habis
Tidak diblokir. Barang fisik yang ada di toko tetap bisa dijual; tampil toast peringatan dan stok menjadi minus (sesuai aturan stok minus di bawah). Badge produk tetap "Habis".

### Pesanan ditahan (`heldOrders`)
`{id, held_at, items:[{product_id, barcode, name, qty, unit_price, cost_price}], discount}`. Hanya di perangkat ini, tidak disinkronkan, belum memengaruhi stok. Menahan pesanan (F4) mengosongkan keranjang; melanjutkan hanya bisa bila keranjang kosong, lalu pesanan dihapus dari `heldOrders`. Harga pada pesanan yang dilanjutkan **diperbarui ke harga produk terkini** bila produk masih ada; produk yang sudah dihapus dibuang dengan pemberitahuan.

### Keranjang aktif
Hanya di memori halaman. Muat ulang halaman = keranjang hilang; gunakan Tahan pesanan untuk menyimpan.

### Indikator
Header menampilkan "N belum terkirim" (jumlah `sales` berstatus `pending`). Pengiriman: tahap 4.

## Push transaksi (tahap 4)

**Status: Direncanakan.** Rancangan di bawah adalah kesepakatan tim; ubah di sini dulu bila ingin berbeda.

### Outbox
Setiap transaksi selesai ditulis ke IndexedDB dalam **satu transaksi Dexie**: baris di `sales` (status lokal `pending`) + pengurangan stok lokal produk. Belum ada panggilan server di jalur kasir.

### Identitas dan nomor struk
- `id` transaksi = UUID dibuat di client. Server memakainya sebagai kunci idempotensi: mengirim ulang transaksi yang sama aman.
- `receipt_no` = `KODEPERANGKAT-YYYYMMDD-0001` (urutan per perangkat per hari). `device_id` dibuat sekali per perangkat dan disimpan di `meta`.

### Endpoint
`POST /api/sync/transactions` (admin, cashier). Body: `{"device_id": "...", "sales": [ {id, receipt_no, cashier_id, shift_id, sold_at, subtotal, discount, total, paid, change, items:[...], payments:[...]} ]}`, maksimum 100 transaksi per permintaan.

Response: `{"results": [ {"id": "...", "status": "created" | "duplicate" | "rejected", "error": "..."} ]}`. Satu transaksi gagal tidak menggagalkan yang lain.

Server, per transaksi, dalam satu `db.Transaction(...)` GORM:
1. Sisipkan `sales`, `sale_items`, `payments` dengan `clause.OnConflict{DoNothing: true}` pada `id` → `duplicate` bila sudah ada.
2. Kurangi `products.stock` dan catat `stock_movements`.
3. Validasi: `total = subtotal - discount`, tunai `paid >= total`, produk milik `store_id` token, `cashier_id` = user token (kecuali admin).

### Stok dan konflik
- **Server adalah sumber kebenaran stok.** Penjualan offline boleh membuat stok **minus** di server; itu dicatat apa adanya (jual dulu, rapikan lewat barang masuk/opname). Jangan menolak penjualan yang sudah terjadi di toko.
- Setelah push, klien menjalankan pull produk sehingga stok lokal mengikuti server.

### Percobaan ulang
Gagal jaringan/5xx → coba lagi dengan jeda bertahap. `4xx` pada satu transaksi (`rejected`) → tandai `failed` di outbox, tampilkan di indikator, jangan diulang otomatis.

### Indikator di UI
Header menampilkan jumlah transaksi belum terkirim; tombol sinkron manual mengirim outbox lalu menarik produk.
