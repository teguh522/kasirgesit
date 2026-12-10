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
- `JWT_SECRET` wajib minimal 32 karakter; server tidak mau start bila kurang.
- Admin pertama dibuat dari `ADMIN_PASSWORD` hanya bila belum ada admin. Setelah itu variabel ini diabaikan.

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

Produksi wajib HTTPS. Service worker dan WebCrypto (`crypto.subtle`, dipakai login offline) hanya tersedia di konteks aman (HTTPS atau `localhost`).

## Yang belum ada (catat sebelum dibangun)

- Pencabutan token/sesi dari server (token berlaku sampai kedaluwarsa).
- Log aktivitas (void, ubah harga) untuk audit.
- Ganti sandi oleh pengguna sendiri.
