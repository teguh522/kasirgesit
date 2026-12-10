# Frontend

Kode: [frontend/](../../frontend/). React 19 + Vite 8 + TypeScript 7, Tailwind v4, shadcn/ui (base-ui), Dexie, React Router.

## Design system

Sumber desain: design system **Kasirgesit** (artifact claude.ai `64ioU4Qwkev1FZBnqF4BFq`: `README.md`, `tokens.json`, preview komponen). Nilai token disalin persis ke [frontend/src/index.css](../../frontend/src/index.css). **Jangan menulis warna/ukuran mentah di komponen**; pakai token. Bila design system berubah, ubah `index.css` dan catat di [changelog.md](changelog.md).

### Pemetaan token ke shadcn

| Token Kasirgesit | Variabel shadcn / Tailwind |
| --- | --- |
| `bg` | `--background` (`bg-background`) |
| `surface` | `--card`, `--popover` (`bg-card`) |
| `surface-sunken` | `--muted`, `--secondary` (`bg-muted`) |
| `ink` / `ink-muted` | `--foreground` / `--muted-foreground` |
| `line` / `line-strong` | `--border` / `--input` (batas input dan tombol sekunder) |
| `primary`, `primary-hover`, `on-primary` | `--primary`, `bg-primary-hover`, `--primary-foreground` |
| `primary-soft` / `primary-text` | `--accent` / `--accent-foreground` (pilihan aktif) |
| `primary-text` | `--destructive` (error dan aksi merusak) |
| `focus` | `--ring` (garis fokus 2px, offset 2px, global di `:focus-visible`) |
| `success`, `warning`, `info` (+ `-soft`) | `text-success`, `bg-success-soft`, dst. |

Tema: `:root` (terang, bawaan) dan `[data-theme="dark"]` / `.dark` (gelap). Diatur oleh [hooks/useTheme.ts](../../frontend/src/hooks/useTheme.ts), disimpan di `localStorage` (`kg.theme`).

Radius: `rounded-sm` 6px (badge, thumbnail), `rounded-md` 10px (tombol, input), `rounded-lg` 16px (kartu, dialog), `rounded-full` untuk chip. Bayangan: `--shadow-card`, `--shadow-pop`.
Ukuran: utilitas `h-touch` (48px, layar kasir) dan `h-control` (40px, halaman admin). Angka uang memakai utilitas `num` (tabular-nums), rata kanan di tabel.
Font: Plus Jakarta Sans (paket `@fontsource-variable`, ikut di-cache offline). Isi 15px/22px; judul panel dan dialog 18px bold; label 13px semibold; keterangan 12px.

### Komponen shadcn yang disesuaikan

| Komponen | Penyesuaian |
| --- | --- |
| `Button` | Varian: `default` (aksi utama, satu per area), `secondary` (bergaris), `outline` (= secondary), `ghost`, `destructive` (**bergaris merah**, wajib ikon + kata kerja + dialog konfirmasi), `link`. Ukuran: `default` 40px, `lg` 48px, `sm`, `icon`, `icon-sm`, `icon-lg`. |
| `Badge` | Radius 6px. Varian status: `success`, `warning`, `danger`, `info`. Selalu berisi kata. |
| `Input`, `Select` | Tinggi 40px, radius 10px, latar `card`, batas `input`. |
| `Dialog`, `AlertDialog` | Judul 18px bold. |
| `Label` | 13px semibold. |
| `Sonner` | Tema mengikuti `useTheme` (bukan `next-themes`). |

Setelah `npx shadcn@latest add <komponen>`: perbaiki impor `cn` (lihat [CLAUDE.md](../../CLAUDE.md#jebakan-yang-pernah-terjadi)) dan cek varian/ukuran yang dipakai komponen baru ada di `button.tsx`.

## Tata letak dan responsif

[components/pos/AppShell.tsx](../../frontend/src/components/pos/AppShell.tsx):

| Lebar | Navigasi | Konten |
| --- | --- | --- |
| ≥ 1024px (`lg`) | Samping kiri tetap, 88px (ikon + label) | Header atas + konten |
| < 1024px | Bar bawah tetap (target sentuh 48px, memperhitungkan safe-area) | Konten dengan padding bawah |

Header: nama toko (dari `GET /api/store`, di-cache), peran + nama pengguna, badge **Online/Offline**, badge "N belum terkirim" (tahap 3, bila > 0), tombol sinkron, tema, keluar (hanya ikon di HP). Navigasi: Kasir, Produk, Laporan, Pengaturan. Banner: peringatan "masuk tanpa internet" dan galat sinkron.

Aturan responsif:
- Tabel di ≥768px, **daftar kartu** di HP. Tidak boleh ada scroll horizontal di 390px.
- Layar kasir (tahap 3): ≥1024px keranjang 360px menempel di kanan; di bawahnya keranjang menjadi bottom sheet dengan tombol Bayar selalu terlihat.
- Target sentuh minimum 48px di layar kasir, 40px di halaman admin.

## Halaman

| Rute | File | Akses | Status |
| --- | --- | --- | --- |
| (tanpa login) | [pages/Login.tsx](../../frontend/src/pages/Login.tsx) | publik | Ada |
| `/` Kasir | [pages/Cashier.tsx](../../frontend/src/pages/Cashier.tsx) | semua | Tahap 3 |
| `/pengaturan` | [pages/Settings.tsx](../../frontend/src/pages/Settings.tsx) | semua; profil toko hanya admin dan online | Tahap 3 |
| `/produk` | [pages/Products.tsx](../../frontend/src/pages/Products.tsx) | semua; tambah/ubah/hapus hanya admin dan online | Ada |
| `/laporan` | `ComingSoon` | semua | Placeholder, tahap 5 |

Gerbang rute ada di [App.tsx](../../frontend/src/App.tsx): tanpa `user` → `Login`; selainnya `SyncProvider` + `AppShell`.

## Pola yang dipakai

- **Baca data dari Dexie** lewat `useLiveQuery` (reaktif). Halaman tidak memanggil server untuk membaca.
- **Tulis data master** (produk) ke server dulu lewat `api()` ([lib/api.ts](../../frontend/src/lib/api.ts)), baru tulis hasilnya ke Dexie. Saat offline tombolnya nonaktif disertai penjelasan.
- `api()` menambahkan token, melempar `ApiError(status, pesan)` untuk balasan server dan `OfflineError` bila tidak ada koneksi. `401` bertoken memanggil handler logout.
- Status koneksi: `useOnline()`; status sinkron: `useSync()`.
- Format: `formatRupiah()`, `parseRupiah()`, `initials()` di [lib/format.ts](../../frontend/src/lib/format.ts).
- Notifikasi singkat: `toast` dari `sonner`. Galat isian: blok `role="alert"` di dalam form.
- Produk tanpa foto menampilkan dua huruf inisial di `bg-muted`.

## Bahasa dan isi

Indonesia, sapaan "Anda", kalimat pendek. Tombol memakai kata kerja ("Bayar", "Simpan produk", "Hapus produk"). Uang `Rp 18.000`. Pesan galat menyebut masalah dan jalan keluar. Tanpa emoji.

## Aksesibilitas

- Fokus keyboard terlihat (2px). `prefers-reduced-motion` dihormati.
- Status tidak hanya warna: kata + ikon (badge stok, badge koneksi).
- Kontras mengikuti token (sudah diverifikasi di design system untuk dua tema).
- Tombol ikon wajib `aria-label`. Chip filter memakai `aria-pressed`. Pesan dinamis memakai `role="status"`/`role="alert"`.

## Layar Kasir (tahap 3)

Mengikuti preview `CashierScreen` di design system.

**Susunan**
- ≥1024px: katalog fleksibel di kiri; panel keranjang **360px menempel di kanan** (`sticky`).
- <1024px: hanya katalog. Bar ringkas di atas bar navigasi bawah: "N item · Rp total" + tombol **Lihat pesanan** dan **Bayar** (selalu terlihat saat keranjang berisi). "Lihat pesanan" membuka keranjang sebagai **bottom sheet** (`Sheet side="bottom"`).

**Katalog**
- Kolom pencarian (placeholder "Pindai atau cari produk (F2)"), chip kategori, grid `repeat(auto-fill, minmax(150px, 1fr))` berisi `ProductCard` (inisial, nama maks 2 baris, harga `num` bold, stok/badge). Kartu = tombol 48px+; ketuk = tambah 1 ke keranjang.
- Hanya produk `active` yang ditampilkan.
- **Pemindai barcode** (USB, mode keyboard) mengetik angka lalu Enter di kolom pencarian: barcode persis → langsung masuk keranjang dan kolom dikosongkan; bila tidak ada yang cocok → toast "Produk dengan barcode ... tidak ditemukan." Bila bukan barcode persis tetapi hasil pencarian tepat 1 produk → masuk keranjang.
- Fokus otomatis ke kolom pencarian hanya pada perangkat dengan penunjuk presisi (`pointer: fine`), agar keyboard layar tidak muncul di HP.

**Keranjang** (`CartPanel`)
- Judul "Pesanan" + tombol ghost "Kosongkan" (dengan dialog konfirmasi bila ada isi).
- Baris: nama, harga satuan, subtotal baris, `QtyStepper` (− / jumlah / +; "−" pada jumlah 1 menghapus baris). Jumlah 1–9999.
- Ringkasan: Subtotal, Diskon (kolom rupiah; dibatasi subtotal), **Total** gaya `display` (32/800).
- Tombol utama **Bayar (F9)** (`size="lg"`, satu-satunya tombol `default`), tombol sekunder **Tahan pesanan (F4)**, dan **Pesanan tertahan (n)** yang membuka daftar (`Sheet`) untuk melanjutkan.
- Keranjang kosong: pesan "Keranjang masih kosong. Pindai atau pilih produk." dan Bayar nonaktif.

**Pembayaran** (`PaymentDialog`)
- Pilihan metode (grup tombol `aria-pressed`): Tunai, QRIS, Transfer.
- Tunai: kolom "Uang diterima", tombol cepat (Uang pas dan pembulatan ke atas ke 10.000/50.000/100.000, maksimum 4 pilihan; fungsi `cashSuggestions`), **Kembalian** gaya `display`. Kurang → pesan "Uang diterima kurang Rp 5.000." dan tombol nonaktif.
- QRIS/Transfer: teks "Pastikan pembayaran Rp X sudah masuk, lalu tandai lunas." + tombol "Tandai lunas".
- Sukses: tampilan hasil (badge "Lunas", total, kembalian bila tunai, nomor struk) dengan tombol **Cetak struk** dan **Transaksi baru** (utama).

**Struk** (`Receipt`)
- Dicetak dengan `window.print()`; CSS `@media print` hanya menampilkan elemen struk, lebar sesuai pengaturan `kg.paper` (58mm atau 80mm), font monospace, tanpa margin halaman.
- Isi: nama toko, alamat, nomor struk, waktu, kasir, daftar item (nama, qty × harga, subtotal), subtotal, diskon, total, metode, dibayar, kembalian, catatan kaki toko.

**Pintasan** (aktif di halaman Kasir): `F2` fokus ke pencarian, `F4` tahan pesanan, `F9` bayar, `Esc` menutup dialog/sheet (bawaan dialog). Pintasan tidak aktif saat dialog terbuka. Hook: [hooks/useShortcuts.ts](../../frontend/src/hooks/useShortcuts.ts).

**Komponen** ([components/pos/](../../frontend/src/components/pos/)): `ProductCard`, `CartPanel`, `QtyStepper`, `PaymentDialog`, `Receipt` (portal ke `<body>`), `HeldOrdersSheet`, `ConfirmDialog` (konfirmasi aksi merusak, dipakai untuk Kosongkan dan Hapus pesanan tertahan), `RupiahInput` (kolom uang bersama, dipakai juga di form produk).

**Daftar pesanan tertahan:** `Sheet` dari kanan; tiap kartu menampilkan waktu, ringkasan item, total, tombol **Hapus** (destructive, dengan konfirmasi) dan **Lanjutkan**.

**Logika murni** (diuji unit, `npm test`): hitung subtotal/diskon/total/kembalian, saran uang, nomor struk, pembentukan transaksi di [lib/cart.ts](../../frontend/src/lib/cart.ts) dan stok pending di [db/stock.ts](../../frontend/src/db/stock.ts). Tes: [lib/cart.test.ts](../../frontend/src/lib/cart.test.ts).

## Halaman Pengaturan (tahap 3)

- **Profil toko** (admin, online): nama, alamat, catatan kaki struk → `PUT /api/store`; hasil ditulis ke `meta.store.profile`. Non-admin atau offline: hanya baca, dengan penjelasan.
- **Struk** (per perangkat): lebar kertas 58mm/80mm (`kg.paper`).
- **Tampilan**: tema terang/gelap (sama dengan tombol di header).
- **Perangkat**: menampilkan kode perangkat (`device.code`) untuk membantu pelacakan nomor struk.

## PWA

Manifest dan service worker dikonfigurasi di [vite.config.ts](../../frontend/vite.config.ts): `display: standalone`, `theme_color #b4141e`, ikon `public/icon-192.png` dan `icon-512.png` (dibuat dari bentuk yang sama dengan `favicon.svg`; ganti bila ada logo resmi). Detail offline: [offline-sync.md](offline-sync.md).
