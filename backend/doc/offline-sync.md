# Offline dan Sinkronisasi

Tujuan: kasir tetap bisa **membuka aplikasi, login, melihat produk, dan berjualan** saat internet mati. Data dikirim ke server saat internet kembali.

Kode: [frontend/src/db/db.ts](../../frontend/src/db/db.ts), [frontend/src/sync/](../../frontend/src/sync/), [frontend/src/lib/auth.tsx](../../frontend/src/lib/auth.tsx), [frontend/src/lib/localAuth.ts](../../frontend/src/lib/localAuth.ts), konfigurasi PWA di [frontend/vite.config.ts](../../frontend/vite.config.ts).

## Lapisan offline

| Lapisan | Mekanisme | Status |
| --- | --- | --- |
| Aplikasi (HTML/JS/CSS/font) | Service worker Workbox, precache seluruh build, `navigateFallback: /index.html` (kecuali `/api/*`) | Ada |
| Data produk | IndexedDB (Dexie), ditarik dari server | Ada |
| Login | Hash PBKDF2 kredensial di IndexedDB | Ada |
| Transaksi | Outbox di IndexedDB | Tahap 3 (ditulis lokal), tahap 4 (dikirim, selesai) |

Service worker **hanya aktif pada build** (`npm run build && npm run preview`), tidak pada `npm run dev`. `registerType: autoUpdate`.

## Skema IndexedDB (Dexie)

Sampai tahap 6: satu database `kasirgesit` (versi 1 sampai 3). **Tahap 7 memecahnya per toko**, lihat [Pemisahan data per toko](#pemisahan-data-per-toko-tahap-7); tabel di bawah menjadi isi database toko.

| Store | Kunci/index | Isi |
| --- | --- | --- |
| `products` | `id`, index `barcode`, `name`, `category`, `updated_at` | salinan produk (tanpa `deleted_at`) |
| `credentials` | `username` | `{salt, hash, iterations, user}` hash PBKDF2-SHA256 210.000 iterasi; **bukan** sandi |
| `meta` | `key` | `products.lastSync` (updated_at terbaru yang diterima), `store.profile` (JSON profil toko), `device.code` (kode perangkat, tahap 3), `receipt.counter.YYYYMMDD` (urutan struk per hari, tahap 3) |
| `sales` (v2) | `id`, index `receipt_no`, `sold_at`, `sync_status` | transaksi selesai di perangkat ini (lihat bawah) |
| `heldOrders` (v2) | `id`, index `held_at` | pesanan yang ditahan |
| `shifts` (v3, tahap 5) | `id`, index `opened_at`, `sync_status` | shift kasir di perangkat ini |

| `activityQueue` (v2, tahap 17) | `id`, index `created_at` | peristiwa yang menunggu dikirim ke log aktivitas (lihat bawah) |
| `writeoffQueue` (v3, tahap 22) | `id`, index `created_at` | laporan barang rusak/kedaluwarsa dari perangkat ini (lihat [Laporan barang rusak](#laporan-barang-rusakkedaluwarsa-tahap-22)) |

**Aturan mengubah skema:** jangan edit `version(1)`. Tambah `version(2).stores({...})` (+ `upgrade` bila perlu), dan catat di [changelog.md](changelog.md).

Penyimpanan lain di `localStorage`: `kg.token` (JWT), `kg.user` (data user sesi), `kg.theme` (`light`|`dark`), `kg.paper` (lebar kertas struk `58`|`80`, per perangkat), `kg.autoprint` (`1` bila "Cetak struk otomatis" di dialog Bayar dicentang, per perangkat). Tahap 7 menambah `kg.session` (JSON `{tenant, stores, active_store_id, features}` dari login/`/me`, dipakai saat offline) dan `kg.tenantCode` (kode usaha terakhir, untuk mengisi form login).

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

1. Login online sukses → token + user disimpan, hash PBKDF2 sandi/PIN disimpan di `credentials` (tahap 7: berkunci `kodeusaha|username`, di database perangkat).
2. Saat offline (`fetch` gagal, bukan balasan server) → sandi/PIN diverifikasi terhadap hash lokal. Berhasil: sesi lokal **tanpa token**.
3. Tanpa token, `needsOnlineLogin = true`: sinkron dinonaktifkan dan banner meminta keluar lalu masuk lagi saat online.
4. Akun yang belum pernah login online di perangkat itu ditolak. Tahap 7: login offline memakai kode usaha + username; toko aktif adalah toko terakhir yang dipakai akun itu di perangkat ini (dari `kg.session`/meta perangkat). Berganti toko hanya bisa saat online (butuh token baru).

Verifikasi lokal hanya membuka data di perangkat itu; tidak memberi akses ke server. Pertimbangan keamanan: [security.md](security.md).

Token JWT berlaku 8 jam. Saat online dan server menjawab `401` pada permintaan bertoken, pengguna dikembalikan ke layar login (data lokal tetap).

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
- `sync_status`: `pending` | `synced` | `failed` (arti dan aturannya di bagian Push transaksi, tahap 4).
- `shift_id` selalu `null` sampai tahap 5.

### Menyimpan transaksi
Satu transaksi Dexie `rw` atas `sales`, `products`, `meta`: (1) naikkan `receipt.counter.<tanggal>`, (2) tulis `sales`, (3) kurangi `products.stock` lokal tiap item. Gagal di tengah = tidak ada yang tersimpan.

### Nomor struk dan kode perangkat
`receipt_no` = `<device.code>-<YYYYMMDD>-<urutan 4 digit>`. Tanggal memakai jam perangkat (zona waktu perangkat). `device.code` = 4 karakter acak dari `ABCDEFGHJKLMNPQRSTUVWXYZ23456789` dibuat sekali per perangkat dan disimpan di `meta`. Urutan naik per perangkat per hari sehingga unik antar perangkat.

### Stok lokal sebelum terkirim
Stok yang tampil di perangkat = **stok server dikurangi jumlah item pada transaksi yang belum `synced`** (`pending` dan `failed`). Konsekuensinya:
- Menjual mengurangi `products.stock` lokal langsung.
- Pull produk dan penyimpanan produk oleh admin harus memakai `applyPendingStock()` ([db/stock.ts](../../frontend/src/db/stock.ts); pembacaan transaksi pending: `loadPendingMap()` di [db/sales.ts](../../frontend/src/db/sales.ts)) agar stok server yang baru diterima tidak membatalkan pengurangan lokal.
- Setelah transaksi berstatus `synced` ia tidak lagi dikurangkan, dan pull berikutnya membawa stok server yang sudah berkurang. **Tandai `synced` lebih dulu, baru pull** (tahap 4).

### Penjualan saat stok tercatat habis
Tidak diblokir. Barang fisik yang ada di toko tetap bisa dijual; tampil toast peringatan dan stok menjadi minus (sesuai aturan stok minus di bawah). Badge produk tetap "Habis".

### Riwayat transaksi (tahap 5c)
Panel Riwayat di layar Kasir membaca `sales` lokal (semua status: `pending`, `failed`, `synced`) tanpa mengubahnya; mencetak ulang tidak mengubah data apa pun. Transaksi lokal **tidak pernah dihapus otomatis** (belum ada pembersihan), jadi `sales` terus bertambah; pembersihan transaksi `synced` lama adalah pekerjaan lanjutan.

### Pesanan ditahan (`heldOrders`)
`{id, held_at, items:[{product_id, barcode, name, qty, unit_price, cost_price}], discount}`. Hanya di perangkat ini, tidak disinkronkan, belum memengaruhi stok. Menahan pesanan (F4) mengosongkan keranjang; melanjutkan hanya bisa bila keranjang kosong, lalu pesanan dihapus dari `heldOrders`. Harga pada pesanan yang dilanjutkan **diperbarui ke harga produk terkini** bila produk masih ada; produk yang sudah dihapus dibuang dengan pemberitahuan.

### Keranjang aktif (tahap 13)
Keranjang yang sedang berjalan disimpan otomatis ke tabel `meta` toko dengan kunci `cart.active` (JSON `{lines, discount, saved_at}`, tanpa perubahan skema Dexie), setiap kali isinya berubah, sehingga tahan mati lampu, tab tertutup, dan muat ulang.
- **Pulih:** saat layar Kasir dibuka dengan keranjang kosong, isi tersimpan dimuat kembali setelah daftar produk siap. Seperti melanjutkan pesanan tahanan, harga mengikuti harga produk terkini dan produk yang sudah tidak dijual dibuang dengan pemberitahuan. Toast: "Keranjang sebelumnya dipulihkan."
- **Dihapus** saat keranjang dikosongkan (Kosongkan, Tahan pesanan) dan **di dalam transaksi yang sama dengan penyimpanan penjualan** (`saveSale`), sehingga mati lampu tepat setelah bayar tidak memunculkan barang yang sudah terjual.
- **Kedaluwarsa:** isi lebih tua dari 24 jam dibuang tanpa dipulihkan. Isi yang rusak atau tak terbaca juga dibuang.
- Tersimpan per toko di perangkat (bukan per kasir): kasir yang bergantian di perangkat dan toko yang sama akan melihat keranjang yang ditinggalkan sebelumnya. Mengganti toko memakai database toko lain, jadi keranjang tiap toko terpisah.

### Indikator
Header menampilkan "N belum terkirim" (jumlah `sales` berstatus `pending`) dan, sejak tahap 4, "N gagal dikirim". Pengiriman: lihat bagian Push transaksi.

## Push transaksi (tahap 4)

**Status: Selesai.** Kontrak endpoint dan aturan validasi: [api.md](api.md#post-apisynctransactions-admin-cashier). Kode klien: `frontend/src/sync/sales.ts`.

### Status transaksi lokal (`sales.sync_status`)

| Status | Arti | Dikurangkan dari stok server saat pull? |
| --- | --- | --- |
| `pending` | belum dikirim (atau gagal jaringan, akan dicoba lagi) | ya |
| `failed` | ditolak server (`rejected`); butuh penanganan | **ya** (barang fisik sudah keluar) |
| `synced` | server sudah menyimpan (`created`/`duplicate`) | tidak (sudah ada di stok server) |

Field tambahan di record lokal (tanpa perubahan skema Dexie): `sync_error?: string` (alasan penolakan), `synced_at?: string`. `applyPendingStock` memakai semua transaksi yang statusnya **bukan `synced`**.

### Alur `syncNow()` (urutan WAJIB)
1. **Kirim transaksi** (`pushSales`): ambil `pending` terurut `sold_at`, kirim per ≤ 50, proses `results`, ulangi sampai habis atau terjadi kegagalan jaringan.
2. **Setelah semua hasil dicatat (`synced`/`failed`)**, baru **tarik** profil toko dan produk (`pullProducts`). Menukar urutan ini membuat stok lokal salah (transaksi dikurangi dua kali atau tidak sama sekali).

### Pemetaan hasil
- `created` / `duplicate` → `synced`, isi `synced_at`.
- `rejected` → `failed`, simpan `error` ke `sync_error`. **Tidak dicoba ulang otomatis.**
- Hasil `error` (gangguan sementara di server), kegagalan jaringan, `5xx`, atau `401` → transaksi tetap `pending`, kirim dihentikan, dicoba lagi pada pemicu berikutnya. (`401`: pengguna diarahkan login ulang; data tetap aman di perangkat.)
- Respons tidak memuat suatu `id` yang dikirim → transaksi itu tetap `pending`.

### Pemicu
Segera setelah transaksi disimpan (bila online), saat kembali online, tiap 60 detik, dan tombol sinkron manual. Satu proses sinkron pada satu waktu.

### Penanganan `failed`
Halaman **Pengaturan** menampilkan kartu "Sinkronisasi": jumlah `pending` dan `failed`, daftar transaksi `failed` (nomor struk + alasan), dan tombol **Coba kirim lagi** (mengembalikan ke `pending`) serta **Kirim sekarang**. MVP **tidak** menyediakan menghapus transaksi `failed` (data penjualan tidak boleh hilang diam-diam); penyebab umumnya data produk/kasir yang tidak dikenal server dan diselesaikan oleh admin.

### Stok dan konflik
- **Server adalah sumber kebenaran stok.** Penjualan offline boleh membuat stok **minus** di server; dicatat apa adanya (rapikan lewat barang masuk atau [stok opname](#stok-opname-tahap-10)). Penjualan yang sudah terjadi di toko tidak pernah ditolak karena stok.
- Admin yang mengubah stok produk saat ada transaksi `pending` di perangkat lain: stok server ditimpa nilai admin, lalu transaksi pending dikurangkan saat tiba. Ini disengaja (admin memegang angka yang dilihatnya). Untuk mencocokkan stok fisik secara resmi pakai [stok opname](#stok-opname-tahap-10).

### Indikator di UI
Header: badge "N belum terkirim" (`pending`) dan badge "N gagal dikirim" (`failed`, gaya `danger`, dengan ikon). Bukan hanya warna.

## Barang masuk dan impor (tahap 5b)

Keduanya **hanya online dan khusus admin**, tidak ada antrean offline (seperti tambah/ubah produk). Setelah berhasil, klien menjalankan `syncNow()` sehingga stok/produk baru turun ke IndexedDB lewat pull biasa (`applyPendingStock` tetap berlaku). Gagal jaringan = pesan galat, tidak ada yang tersimpan; coba lagi setelah online.

## Shift (tahap 5)

**Status: Selesai.** Kontrak server: [api.md](api.md#post-apisyncshifts-admin-cashier). Kode klien: `frontend/src/db/shifts.ts`, `frontend/src/sync/shifts.ts`, `frontend/src/lib/shift.ts` (hitungan kas).

**Kode perangkat** (`device.code`) dibuat saat **pertama dibutuhkan** (membuka shift atau menyimpan transaksi, mana yang lebih dulu) lewat `db/device.ts`, karena `device_id` wajib terisi saat mengirim shift.

### Record lokal (`shifts`, Dexie v3)
`{id, cashier_id, cashier_name, device_code, opened_at, closed_at|null, opening_cash, expected_cash?, counted_cash?, note?, sync_status: "pending"|"synced"|"failed", sync_error?}`. Migrasi v2 → v3 hanya menambah tabel; data lama tidak berubah.

### Aturan
- **Satu shift terbuka per perangkat.** Penjualan hanya bisa dicatat bila ada shift terbuka (`saveSale` menolak dengan pesan "Buka shift dulu."). Kasir lain boleh menjual di shift yang terbuka; pembuka tetap tercatat. Ganti orang = tutup lalu buka shift baru.
- **Buka shift** = tulis record dengan `closed_at = null` (`opening_cash` ≥ 0), `sync_status = pending`. Offline pun bisa.
- **Tutup shift**: klien menghitung `expected_cash = opening_cash + Σ payments cash` dari `sales` lokal dengan `shift_id` shift itu; kasir mengisi `counted_cash` dan catatan; selisih ditampilkan sebelum konfirmasi. Setelah ditutup, record tidak berubah dan `sync_status = pending` lagi.
- Setiap `sales.shift_id` diisi id shift terbuka saat transaksi disimpan (dalam transaksi Dexie yang sama).

### Urutan `syncNow()` sejak tahap 5
1. `pushShifts` (shift `pending`, ≤ 50 per permintaan, urut `opened_at`),
2. `pushSales`,
3. tarik profil toko + produk.

Shift lebih dulu karena server menolak transaksi dengan `shift_id` yang belum dikenal. Pemetaan hasil sama dengan transaksi: `created`/`updated`/`duplicate` → `synced`; `rejected` → `failed` (+ `sync_error`, muncul di kartu Sinkronisasi dengan tombol "Coba kirim lagi"); `error`/jaringan → tetap `pending` dan berhenti. Bila `pushShifts` gagal karena jaringan, `pushSales` tidak dijalankan.

## Masa langganan di sesi (tahap 24)

`SessionInfo` (localStorage `kg.session`) menyimpan `subscription {plan, start, end}`; diperbarui saat login, ganti toko, dan `refreshSession` saat sinkron. Banner dihitung dari `end` dan tanggal perangkat sehingga bekerja offline. Penegakan tetap di server: bila usaha melewati masa tenggang, sinkron dan masuk ulang ditolak `403` dengan pesan perpanjangan; data di perangkat tetap aman dan terkirim setelah langganan diperpanjang.

## Antrean aktivitas (tahap 17)
Tabel `activityQueue` (Dexie v2 di database toko): `{id uuid, type: "receipt.reprint", at (ISO, waktu perangkat), user_id, receipt_no, created_at}`. Saat struk dicetak ulang (Riwayat transaksi, tombol Cetak ulang) satu baris ditulis **sebelum** dialog cetak dibuka, offline pun bisa. `syncNow()` menambah langkah **terakhir**: kirim antrean (`POST /api/sync/activity`, ≤ 100 per permintaan, urut `created_at`); baris dengan hasil `created`, `duplicate`, atau `rejected` dihapus dari antrean (ditolak tidak diulang karena akan ditolak lagi); kegagalan jaringan atau server membiarkannya untuk dicoba lagi. Kegagalan langkah ini **tidak** menggagalkan sinkron transaksi (urutan transaksi, shift, dan tarik produk tidak berubah). Antrean dikirim memakai token pengguna yang sedang masuk; `user_id` di tiap baris tetap pelaku sebenarnya. Tidak ada batas ukuran antrean selain wajar (satu baris kecil per cetak ulang).

## Supplier dan PO (tahap 8)
Online saja, seperti Laporan dan Barang masuk: tidak ada tabel Dexie baru dan tidak ada outbox. Halaman Pembelian meminta data langsung ke server; offline menampilkan "Pembelian butuh internet". Daftar produk untuk memilih barang di PO diambil dari tabel `products` lokal (hasil pull). Setelah barang diterima, klien memicu sinkronisasi agar stok dan harga beli terbaru ikut tertarik ke perangkat.

## Sesi dicabut (tahap 16)
Bila server menjawab `401` pada token (sandi diganti atau akun dinonaktifkan di perangkat lain), klien keluar seperti biasa (`kg.token` dan sesi dihapus). **Data lokal di Dexie, termasuk transaksi belum terkirim, tidak dihapus**; setelah masuk lagi dengan sandi yang benar, transaksi dikirim seperti biasa. Login offline tidak bisa dicabut dari server (lihat [security.md](security.md#pencabutan-sesi-tahap-16)).

## Ganti sandi (tahap 12)
Hanya online (server dihubungi dulu). Setelah server menjawab `200` dengan token baru (tahap 16), klien menyimpan token itu dan menghitung ulang hash PBKDF2 dari sandi baru dan menimpa `deviceDb.credentials` untuk `kodeusaha|username` (`saveCredential`, sesi dipertahankan) sehingga login offline berikutnya di perangkat ini memakai sandi baru. Di perangkat lain, hash lokal lama tetap ada sampai login online berikutnya di sana.

## Stok opname (tahap 10)
Online saja, seperti Pembelian dan Laporan: tidak ada tabel Dexie baru dan tidak ada outbox. Halaman Stok opname meminta data langsung ke server; offline menampilkan "Stok opname butuh internet". Daftar produk untuk dicari/dipindai diambil dari tabel `products` lokal (hasil pull). Setelah opname **selesai**, klien memicu sinkronisasi agar stok baru ikut tertarik ke perangkat.

**Aturan snapshot.** Server menyimpan `system_qty` = stok server **saat produk itu dihitung**, dan saat selesai menerapkan `stock = stock + (counted_qty − system_qty)`. Penjualan yang tiba di server antara waktu hitung dan waktu selesai tidak hilang. **Risiko yang diterima:** penjualan yang terjadi di rak sebelum produk dihitung tetapi **baru tiba di server sesudahnya** (kasir offline) akan mengurangi stok sekali lagi sehingga stok sistem lebih rendah dari fisik. Mitigasi: layar opname memperingatkan bila perangkat ini masih punya transaksi `pending`/`failed` (hitungan yang sama dengan badge "belum terkirim"), dan meminta semua kasir menekan Kirim sekarang sebelum mulai menghitung. Opname tidak mengunci penjualan.

## Laporan barang rusak/kedaluwarsa (tahap 22)
Tabel `writeoffQueue` (Dexie **version 3** di database toko; jangan ubah versi 1 dan 2): `{id uuid, product_id, barcode, name, unit, qty, reason, note, reported_by, reported_at, created_at, sync_status: "pending" | "failed" | "synced", sync_error?, number?}`. Kasir (atau admin) melapor dari halaman Produk: satu baris ditulis ke antrean, **offline pun bisa**; stok lokal **tidak** diubah (stok baru berkurang setelah admin menyetujui dan produk ditarik lewat sinkron biasa). `syncNow()` menambah langkah `pushWriteoffs()` setelah `pushSales()` dan sebelum tarik produk, per 100 (`POST /api/sync/writeoffs`): `created`/`duplicate` → `synced` (nomor dari server disimpan); `rejected` → `failed` beserta pesan server (**tidak dihapus**, agar pelapor melihatnya; dibersihkan manual); kegagalan jaringan/server membiarkan `pending`. Baris `synced` dihapus setelah 7 hari. Kegagalan langkah ini tidak menggagalkan sinkron transaksi. Status persetujuan (disetujui/ditolak) hanya terlihat di halaman admin `/rusak`; pelapor melihat "Terkirim ke admin".

## Retur ke supplier (tahap 21)
Online saja, seperti Pembelian: tidak ada tabel Dexie baru dan tidak ada outbox. Halaman Pembelian (tab Retur) meminta data langsung ke server; produk dipilih dari data produk lokal hanya sebagai daftar pilihan, sedangkan stok dan harga yang berlaku diperiksa server. Setelah retur tersimpan, klien memicu sinkronisasi agar stok yang berkurang ikut tertarik ke perangkat ini (perangkat lain pada sinkron berikutnya). Penjualan offline yang belum terkirim ke server tidak diperhitungkan saat server memeriksa stok; bila stok server lebih rendah dari yang terlihat di perangkat, retur ditolak dengan pesan stok kurang.

## Retur penjualan (tahap 11)
Online saja, seperti Pembelian, Stok opname, dan Laporan: tidak ada tabel Dexie baru dan tidak ada outbox. Halaman Retur meminta data langsung ke server dan hanya bisa meretur struk yang **sudah ada di server**. Struk yang masih `pending`/`failed` di perangkat kasir harus terkirim dulu (Kirim sekarang di Pengaturan); mencarinya di halaman Retur tidak menemukannya. Setelah retur berhasil, klien memicu sinkronisasi agar stok barang yang masuk stok ikut tertarik ke perangkat ini (perangkat lain mendapatkannya pada sinkron berikutnya). Retur **tidak mengubah** struk di Dexie (riwayat struk di layar Kasir tetap menampilkan struk asli) dan **tidak mengubah** rekap kas shift di perangkat: koreksinya dilakukan di laporan (retur tunai dikurangkan dari selisih kas shift yang dipilih).

## Pemisahan data per toko (tahap 7)

**Status: Direncanakan.** Alasan: satu perangkat bisa dipakai di toko berbeda atau tenant berbeda; katalog, transaksi tertunda, dan nomor struk tidak boleh tercampur. Kode: `frontend/src/db/db.ts`, `frontend/src/db/device.ts`.

### Dua jenis database
| Database | Nama | Isi |
| --- | --- | --- |
| Perangkat | `kasirgesit-device` | hanya `credentials` (kunci `kodeusaha\|username`; isi: `salt`, `hash`, `iterations`, `user`, dan `session` terakhir akun itu: tenant, daftar toko, toko aktif, fitur). Dipakai login offline |
| Toko | `kasirgesit-<kodeusaha>-<storeId>` | `products`, `sales`, `heldOrders`, `shifts`, `meta` (`products.lastSync`, `store.profile`, `receipt.counter.YYYYMMDD`). Skema Dexie: satu versi (1) yang memuat semua tabel |

- Fungsi di `db/*.ts` dan `sync/*.ts` memakai **database toko aktif** (satu instance modul yang diganti saat berganti toko), lewat satu penunjuk stabil `db` yang diarahkan ke database toko aktif. Setelah login atau ganti toko, antarmuka di bawah gerbang aplikasi dipasang ulang (`key` = nama database) sehingga semua kueri langsung memakai database toko baru.
- **Kode perangkat** (`device.code`) satu per perangkat dan disimpan di `localStorage` (`kg.device`), bukan IndexedDB, karena dibaca di dalam transaksi Dexie database toko dan satu transaksi tidak bisa menjangkau dua database. Toko terakhir per usaha: `kg.lastStore.<kodeusaha>`; kode usaha terakhir: `kg.tenantCode`. Nomor struk `KODE-YYYYMMDD-0001` tetap unik antar perangkat; penghitung struk ada per toko supaya urutan tidak melompat. Nomor struk tetap unik per toko di server (`store_id, receipt_no`), jadi dua toko boleh memakai urutan yang sama.
- Sinkron (`syncNow`) selalu bekerja untuk toko aktif saja. Token membawa `sid` yang sama dengan database aktif; bila berbeda (mis. token lama), sinkron berhenti dan meminta login ulang.

### Ganti toko
Hanya online (`POST /api/auth/switch-store`). Sebelum pindah, klien menghitung transaksi dan shift yang belum terkirim di toko lama; bila ada, pengguna diperingatkan ("Masih ada N transaksi belum terkirim di <toko lama>. Kirim dulu agar tidak tertunda."), dengan pilihan **Kirim dulu** (menjalankan `syncNow` untuk toko lama), **Tetap pindah** (data tetap aman di database toko lama dan terkirim saat pengguna kembali ke toko itu), atau **Batal**. Shift terbuka di toko lama tetap terbuka di perangkat ini.

### Database lama `kasirgesit`
Sebelum tahap 7 data lokal ada di satu database `kasirgesit`. Karena belum ada perangkat produksi, **tidak ada migrasi**: database itu tidak dipakai lagi dan tidak dibaca. Di perangkat pengembangan, hapus lewat DevTools (Application > IndexedDB) bila ingin membersihkan.

### Fitur dan daftar toko saat offline
`kg.session` menyimpan daftar fitur aktif dan toko yang boleh diakses dari login atau `/api/me` terakhir. Saat offline, menu dan modul mengikuti salinan ini. Fitur yang baru dimatikan di server berhenti berlaku di perangkat paling lambat saat perangkat online dan menyegarkan `/api/me` (di `syncNow`), dan server tetap menolak (`403`) endpoint modul yang mati.
