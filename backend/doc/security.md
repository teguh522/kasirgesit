# Keamanan dan Hak Akses

Kode: [middleware.go](../internal/middleware/middleware.go), [handlers/auth.go](../internal/handlers/auth.go), [handlers/user.go](../internal/handlers/user.go), [frontend/src/lib/localAuth.ts](../../frontend/src/lib/localAuth.ts).

## Peran

| Aksi | admin | cashier |
| --- | --- | --- |
| Lihat produk, profil toko | ya | ya |
| Tambah/ubah/hapus produk | ya | tidak |
| Kelola pengguna | ya | tidak |
| Transaksi/kasir (tahap 3) | ya | ya |

Hak akses **ditegakkan di server** (`RequireRole`). Menyembunyikan tombol di UI hanya kenyamanan, bukan pengaman.

## Autentikasi

- Login `POST /api/auth/login`. Sandi admin minimal 8 karakter; PIN kasir minimal 4 karakter.
- Disimpan bcrypt (`DefaultCost`). Respons login memakai pesan sama untuk "user tidak ada" dan "sandi salah", dan tetap menjalankan bcrypt dummy agar waktu respons seragam.
- **Batas percobaan:** 5 gagal per menit per `username|IP` → `429`. Penting karena PIN pendek. Disimpan di memori proses (hilang saat restart; belum cocok untuk banyak instance). IP dari `RemoteAddr` saja, **bukan** `X-Forwarded-For` (bisa dipalsukan). Bila nanti di belakang reverse proxy, ubah dengan sengaja dan catat di sini.
- JWT HS256, berlaku 12 jam, klaim: `sub` (user id), `sid` (store id), `role`. Hanya HS256 yang diterima (`WithValidMethods`), token `alg:none` ditolak.
- `JWT_SECRET` wajib minimal 32 karakter; server tidak mau start bila kurang. Nilai dibaca dari environment atau `backend/.env` (environment menang). `.env` ada di `.gitignore`; jangan di-commit dan jangan ditempel ke tiket/chat.
- Admin pertama dibuat dari `ADMIN_PASSWORD` hanya bila belum ada admin. Setelah itu variabel ini diabaikan.

## Pengiriman transaksi (`POST /api/sync/transactions`)

- Dibuka untuk admin dan kasir. **Model kepercayaan:** semua staf toko yang login dipercaya mengirim transaksi, termasuk milik kasir lain, karena satu perangkat dipakai bergantian. Pengirim selalu dicatat di `sales.synced_by` untuk audit.
- Server **tidak mempercayai total dari klien**: ia memeriksa ulang aritmetika (subtotal, diskon, total, pembayaran, kembalian) dan menolak yang tidak cocok. Harga dan nama pada transaksi adalah salinan dari perangkat (sengaja, agar riwayat tidak berubah); server tidak membandingkannya dengan harga produk saat ini.
- Risiko yang diterima di MVP: staf yang berniat buruk bisa mengirim transaksi dengan harga yang ia pilih sendiri atas nama kasir lain. Mitigasi: `synced_by`, `device_id`, dan `created_at` tersimpan; log aktivitas/pengendalian harga: setelah MVP.
- Idempotensi lewat `id` UUID dan unique `receipt_no` per toko mencegah transaksi ganda.
- Batas: ≤ 100 transaksi per permintaan, ≤ 200 item per transaksi, body ≤ 1 MiB.

## Isolasi toko

`store_id` selalu diambil dari token, tidak dari body/query. Setiap query data menyertakan `store_id`. Akses ke ID milik toko lain menghasilkan `404`.

## Input

- Body maks 1 MiB, field tak dikenal ditolak.
- Pencarian `LIKE` meng-escape `%`, `_`, `\`.
- Semua akses DB lewat GORM dengan parameter (tanpa string SQL gabungan dari input).

## CORS

Hanya origin di `CORS_ORIGINS` (default `http://localhost:5173`) yang mendapat header CORS. Origin lain tidak diberi header apa pun. Saat frontend disajikan dari origin yang sama (produksi, satu binary) CORS tidak dipakai.

## Sisi browser: keputusan dan risiko

| Data | Disimpan di | Risiko / catatan |
| --- | --- | --- |
| JWT | `localStorage` | Bisa dibaca skrip bila ada XSS. Mitigasi: tidak ada `dangerouslySetInnerHTML`, React meng-escape; tinjau ulang bila menambah konten HTML dari luar. Perlu offline, jadi cookie httpOnly tidak dipakai di MVP. |
| Hash kredensial | IndexedDB | PBKDF2-SHA256 210.000 iterasi + salt acak per akun. Pelaku yang punya akses ke perangkat bisa mencoba menebak PIN pendek secara offline; karena itu perangkat kasir harus dilindungi (kunci layar OS, akun OS tersendiri). Batas percobaan **tidak** berlaku untuk verifikasi offline. |
| Data produk | IndexedDB | Tidak rahasia, tetapi memuat harga beli. Dipakai kasir; pertimbangkan menyembunyikan `cost_price` dari kasir sebelum multi-toko. |

Keluar (logout) menghapus token dan user sesi, tetapi **tidak** menghapus data lokal dan hash kredensial (agar kasir lain bisa masuk offline di perangkat yang sama).

## Transport

Produksi wajib HTTPS (sertifikat dan blok TLS ditulis `certbot --nginx` di server; HSTS opsional ditambahkan di nginx; lihat [deployment.md](deployment.md)). Server menambah header `X-Content-Type-Options`, `X-Frame-Options: DENY`, `Referrer-Policy`, dan `Content-Security-Policy` ketat pada semua jawaban. Dengan `TRUSTED_PROXY=true` (hanya bila `app` tidak bisa dijangkau langsung dari internet) alamat klien untuk pembatas login diambil dari entri terakhir `X-Forwarded-For`, yang diatur nginx dengan `proxy_set_header X-Forwarded-For $remote_addr;`; tanpa itu dipakai alamat sambungan langsung. Service worker dan WebCrypto (`crypto.subtle`, dipakai login offline) hanya tersedia di konteks aman (HTTPS atau `localhost`).

## Cetak ulang struk (tahap 5c)

- Admin dan kasir boleh mencetak ulang struk transaksi di perangkat ini. Salinan **ditandai "CETAK ULANG"** dan memuat waktu cetak ulang, tetapi tindakan **tidak dicatat** di mana pun (tidak ada log audit, belum ada hitungan cetak ulang). Risiko yang diterima di MVP: salinan struk bisa dicetak berulang tanpa jejak; log aktivitas ada di daftar "belum ada".
- Hanya membaca data lokal; tidak ada endpoint server baru.

## Shift dan laporan (tahap 5)

- `POST /api/sync/shifts` mengikuti model kepercayaan yang sama dengan transaksi: staf toko mana pun boleh mengirim, pengirim dicatat di `shifts.synced_by`. `store_id` selalu dari token. Shift tertutup tidak bisa diubah lagi (mencegah mengubah selisih kas belakangan).
- `expected_cash` dan `counted_cash` adalah angka dari perangkat dan **tidak diverifikasi server** (risiko yang diterima di MVP; selisih tetap terlihat di laporan).
- `GET /api/reports/daily` hanya admin karena memuat harga modal dan laba.

## Barang masuk dan impor (tahap 5b)

- Kedua endpoint hanya admin; `store_id` dari token. Impor memakai batas 1000 baris dan body ≤ 1 MiB (batas `httpx.Decode`), semua dalam satu transaksi database.
- Parsing CSV terjadi di klien; server tetap memvalidasi ulang setiap baris (klien tidak dipercaya).
- Risiko yang diterima: impor dengan barcode sama menimpa nama/harga produk yang ada (disengaja, itu fungsi impor); stok tidak pernah ditimpa oleh impor. Belum ada log aktivitas siapa mengimpor apa.

## Yang belum ada (catat sebelum dibangun)

- Pencabutan token/sesi dari server (token berlaku sampai kedaluwarsa).
- Log aktivitas (void, ubah harga) untuk audit.
- Ganti sandi oleh pengguna sendiri.
