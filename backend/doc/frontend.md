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
| `Button` | Varian: `default` (aksi utama, satu per area), `secondary` (bergaris), `outline` (= secondary), `ghost`, `destructive` (**bergaris merah**, wajib ikon + kata kerja + dialog konfirmasi), `link`. Ukuran: `default` 40px, `lg` 48px, `sm` (**juga 40px**, hanya teks 14px), `icon` 40px, `icon-sm` 36px (khusus tombol tutup bawaan dialog), `icon-lg` 48px. **Hanya dua tinggi**: 40px dan 48px (lihat aturan di bawah). |
| `Badge` | Radius 6px. Varian status: `success`, `warning`, `danger`, `info`. Selalu berisi kata. |
| `Input`, `Select` | Tinggi 40px, radius 10px, latar `card`, batas `input`. |
| `Dialog`, `AlertDialog` | Judul 18px bold. |
| `Label` | 13px semibold. |
| `Sonner` | Tema mengikuti `useTheme` (bukan `next-themes`). |

### Aturan tinggi tombol

1. **Hanya dua tinggi: 40px (`size-control`) dan 48px (`size-touch`).** Jangan membuat tinggi lain.
2. **Tombol yang berdampingan atau bertumpuk dalam satu baris/grup harus sama tinggi.** Satu tombol utama yang lebih tinggi di samping tombol lain **tidak** diperbolehkan.
3. **Layar kasir memakai 48px (`size="lg"`) untuk semua tombol aksi:** panel keranjang (Bayar, Tahan pesanan, Pesanan tertahan), footer dialog Bayar, dan footer dialog hasil pembayaran. Alasannya target sentuh.
4. **Halaman admin dan dialog admin memakai 40px (`default`)**: Produk, Pengaturan, form produk, konfirmasi hapus.
5. Tombol kecil bergaya teks di dalam kartu atau judul (mis. "Kosongkan") memakai `default`/`sm`, yang sekarang sama-sama 40px.
6. Kolom isian ikut aturan yang sama dengan tombol di sebelahnya: 40px di admin, 48px di kasir (`h-touch`).

Setelah `npx shadcn@latest add <komponen>`: perbaiki impor `cn` (lihat [CLAUDE.md](../../CLAUDE.md#jebakan-yang-pernah-terjadi)) dan cek varian/ukuran yang dipakai komponen baru ada di `button.tsx`.

## Tata letak dan responsif

[components/pos/AppShell.tsx](../../frontend/src/components/pos/AppShell.tsx):

| Lebar | Navigasi | Konten |
| --- | --- | --- |
| ≥ 1024px (`lg`) | Samping kiri tetap, 88px (ikon + label) | Header atas + konten |
| < 1024px | Bar bawah tetap (target sentuh 48px, memperhitungkan safe-area). **Bisa digeser ke samping** bila item tidak muat (admin dengan banyak modul): tiap item minimal 4,5rem, bilah `overflow-x-auto` tanpa scrollbar tampak, dan item aktif otomatis digulir ke tengah saat halaman berpindah. Kasir dengan sedikit menu tetap membagi lebar rata | Konten dengan padding bawah |

Header: nama toko (dari `GET /api/store`, di-cache; tahap 7: **pemilih toko**, lihat bagian Multi-tenant), peran + nama pengguna, badge **Online/Offline**, badge "N belum terkirim" (tahap 3, bila > 0) dan badge "N gagal dikirim" (tahap 4, `danger`, dengan ikon, bila > 0), tombol sinkron, tema, keluar (hanya ikon di HP). Navigasi: Kasir, Produk, Laporan, Pengaturan. Banner: peringatan "masuk tanpa internet" dan galat sinkron.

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
| `/produk` | [pages/Products.tsx](../../frontend/src/pages/Products.tsx) | semua; tambah/ubah/hapus, barang masuk, dan impor CSV hanya admin dan online | Ada (barang masuk + impor: tahap 5b) |
| `/laporan` | [pages/Reports.tsx](../../frontend/src/pages/Reports.tsx) | admin (menu disembunyikan untuk kasir; rute mengarahkan ke `/`); tahap 7: fitur `reports.sales`/`reports.stock` | Tahap 5 |
| `/pembelian` | `pages/Purchasing.tsx` | admin/owner; fitur `purchasing`; hanya online | Tahap 8 (Selesai) |
| `/toko` | [pages/Stores.tsx](../../frontend/src/pages/Stores.tsx) | owner (dibuka dari kartu "Kelola usaha" di Pengaturan) | Tahap 7d (Selesai) |
| `/pengguna` | [pages/Users.tsx](../../frontend/src/pages/Users.tsx) | owner (dibuka dari kartu "Kelola usaha" di Pengaturan) | Tahap 7d (Selesai) |
| `/platform` | [pages/Platform.tsx](../../frontend/src/pages/Platform.tsx) | platform admin (token terpisah, hanya online) | Tahap 7e (Selesai) |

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
- Keranjang otomatis tersimpan dan dipulihkan setelah muat ulang atau mati lampu (tahap 13; aturan di [offline-sync.md](offline-sync.md#keranjang-aktif-tahap-13)). Setelah dipulihkan muncul toast "Keranjang sebelumnya dipulihkan."
- Keranjang kosong: pesan "Keranjang masih kosong. Pindai atau pilih produk." dan Bayar nonaktif.

**Pembayaran** (`PaymentDialog`)
- Pilihan metode (grup tombol `aria-pressed`): Tunai, QRIS, Transfer.
- Tunai: kolom "Uang diterima", tombol cepat (Uang pas dan pembulatan ke atas ke 10.000/50.000/100.000, maksimum 4 pilihan; fungsi `cashSuggestions`), **Kembalian** gaya `display`. Kurang → pesan "Uang diterima kurang Rp 5.000." dan tombol nonaktif.
- QRIS/Transfer: teks "Pastikan pembayaran Rp X sudah masuk, lalu tandai lunas." + tombol "Tandai lunas".
- Pintasan keyboard: lihat bagian Pintasan di bawah (Enter/F9 selesaikan, F10 selesaikan + cetak, sakelar cetak otomatis).
- Sukses: tampilan hasil (badge "Lunas", total, kembalian bila tunai, nomor struk) dengan tombol **Cetak struk** dan **Transaksi baru** (utama).

**Riwayat transaksi dan cetak ulang** (tahap 5c, Selesai)
- Tombol **Riwayat** (`secondary`, ikon `History`) di baris shift (di sebelah Tutup shift; di HP (< 640px) keduanya pindah ke baris sendiri di bawah keterangan shift, berdampingan dengan lebar sama) membuka panel samping (`Sheet`, seperti Pesanan tertahan). Bisa dipakai kasir maupun admin, offline pun bisa.
- Isi panel: kolom cari **nomor struk** (potongan, tak peka huruf besar/kecil), pilihan **Hari ini** (bawaan) / **Semua**, lalu daftar transaksi **terbaru lebih dulu, maksimal 100**. Tiap baris: nomor struk, waktu, kasir, total (`num`), metode bayar, ringkasan item ("2× Kopi, 1× Roti", maksimal 2 baris), **status kirim dengan kata + ikon** (`Terkirim`, `Belum terkirim`, `Gagal dikirim`), dan tombol **Cetak ulang** (`sm`, 40px, ikon `Printer`). Kosong: "Belum ada transaksi." / "Transaksi tidak ditemukan."
- Cetak ulang memakai komponen `Receipt` yang sama dengan lebar kertas pengaturan, tetapi dengan prop `copy`: struk diberi baris **"*** CETAK ULANG ***"** di atas dan **"Dicetak ulang: <tanggal jam>"** di bawah, supaya salinan tidak bisa dikira struk asli. Isi (item, harga, total, kasir, waktu transaksi, nomor struk) **diambil dari transaksi tersimpan**, bukan dihitung ulang dari harga produk saat ini.
- Hanya transaksi yang dibuat di **perangkat ini** (IndexedDB). Transaksi perangkat lain atau yang sudah dibersihkan tidak ada; riwayat lintas perangkat dari server belum tersedia.
- Tidak ada pembatasan peran. Setiap cetak ulang dicatat ke antrean lokal dan dikirim ke log aktivitas saat online (tahap 17; lihat [offline-sync.md](offline-sync.md#antrean-aktivitas-tahap-17) dan [security.md](security.md)). Kasir tidak melihat log itu; hanya owner.

**Struk** (`Receipt`)
- Dicetak dengan `window.print()`; CSS `@media print` hanya menampilkan elemen struk, lebar sesuai pengaturan `kg.paper` (58mm atau 80mm), font monospace, tanpa margin halaman.
- Prop `copy` (cetak ulang) menambah penanda "*** CETAK ULANG ***" dan waktu cetak ulang.
- Isi: nama toko, alamat, nomor struk, waktu, kasir, daftar item (nama, qty × harga, subtotal), subtotal, diskon, total, metode, dibayar, kembalian, catatan kaki toko.

**Pintasan** (aktif di halaman Kasir): `F2` fokus ke pencarian, `F4` tahan pesanan, `F9` bayar, `Esc` menutup dialog/sheet (bawaan dialog). Pintasan halaman tidak aktif saat dialog terbuka. **Di dialog Bayar (tahap 9):** `Enter` (saat fokus di kolom uang, bukan di tombol) atau `F9` = **Selesaikan pembayaran** / **Tandai lunas**, tanpa perlu mouse; sakelar **Cetak struk otomatis** (di atas tombol, bawaan mati, disimpan per perangkat di `kg.autoprint`) mencetak struk begitu transaksi tersimpan; `F10` = selesaikan **dan cetak struk** sekali ini. Di layar "Pembayaran selesai": fokus awal di **Transaksi baru** sehingga `Enter` memulai transaksi baru, `P` atau `F8` = cetak struk. Label tombol memuat petunjuk tombol, mis. "Selesaikan pembayaran (F9)". Hook: [hooks/useShortcuts.ts](../../frontend/src/hooks/useShortcuts.ts).

**Komponen** ([components/pos/](../../frontend/src/components/pos/)): `ProductCard`, `CartPanel`, `QtyStepper`, `PaymentDialog`, `Receipt` (portal ke `<body>`), `HeldOrdersSheet`, `HistorySheet` (riwayat + cetak ulang), `DatePicker` (tombol + `Popover` + `Calendar` shadcn, lokal Indonesia, dipakai di Laporan), `ConfirmDialog` (konfirmasi aksi merusak, dipakai untuk Kosongkan dan Hapus pesanan tertahan), `RupiahInput` (kolom uang bersama, dipakai juga di form produk).

**Daftar pesanan tertahan:** `Sheet` dari kanan; tiap kartu menampilkan waktu, ringkasan item, total, tombol **Hapus** (destructive, dengan konfirmasi) dan **Lanjutkan**.

**Logika murni** (diuji unit, `npm test`): hitung subtotal/diskon/total/kembalian, saran uang, nomor struk, pembentukan transaksi di [lib/cart.ts](../../frontend/src/lib/cart.ts) dan stok pending di [db/stock.ts](../../frontend/src/db/stock.ts). Tes: [lib/cart.test.ts](../../frontend/src/lib/cart.test.ts).

## Shift di layar Kasir (tahap 5)

- **Tanpa shift terbuka**: layar Kasir menampilkan kartu "Buka shift" (isian **Modal awal**, tombol `Buka shift` 48px) sebagai pengganti katalog dan keranjang. Tidak ada cara menjual tanpa shift.
- **Dengan shift terbuka**: di atas katalog ada baris ringkas "Shift dibuka 08:00 oleh Sari" dan tombol `Tutup shift` (`secondary`, ikon).
- **Dialog Tutup shift**: ringkasan (jumlah transaksi, total per metode bayar, modal awal, **kas seharusnya**), isian **Uang fisik di laci**, selisih ditampilkan dengan kata + ikon ("Pas", "Lebih Rp 5.000", "Kurang Rp 5.000"; bukan hanya warna), isian **Catatan** (opsional), tombol `Tutup shift` dan `Batal` (tinggi sama). Penutupan membutuhkan konfirmasi lewat tombol itu sendiri; setelah tertutup, kartu "Buka shift" tampil lagi.
- Pesan: "Buka shift dulu sebelum berjualan.", "Shift ditutup. Selisih kas: Pas."

## Halaman Laporan (tahap 5)

Hanya admin dan **hanya online** (data dari `GET /api/reports/daily`). Offline: kartu "Laporan butuh internet. Sambungkan lalu muat ulang." **Rentang dan ekspor (tahap 5d):** dua pemilih tanggal **Dari** dan **Sampai** (bawaan keduanya hari ini; Sampai tidak boleh sebelum Dari, otomatis menyesuaikan; maks 366 hari, selebihnya pesan "Rentang terlalu panjang. Pilih maksimal 1 tahun.") dan pintasan **Hari ini / 7 hari / Bulan ini**. Dua tombol ekspor (hanya aktif bila laporan sudah termuat): **Cetak / simpan PDF** (`window.print()`; tata letak A4 khusus cetak berisi nama toko, rentang tanggal, waktu cetak, ringkasan, tabel Per hari bila rentang > 1 hari, Per metode bayar, Per kasir, Produk terlaris, Shift; elemen layar disembunyikan lewat `@media print`; pengguna memilih "Simpan sebagai PDF" di dialog cetak) dan **Unduh Excel** (berkas `.csv` UTF-8 dengan BOM, pemisah `;` agar terbuka rapi di Excel berlokal Indonesia, nama `laporan-TTTT-BB-HH_sd_TTTT-BB-HH.csv`; berisi bagian Ringkasan, Per hari, Per metode bayar, Per kasir, Produk terlaris, Shift; angka uang polos tanpa "Rp" dan titik agar bisa dihitung; sel diawali `= + - @` diberi apostrof pencegah injeksi rumus). Pembuat CSV ada di `lib/reportCsv.ts` (diuji). Berikut perilaku pemilih tanggal:
Isi: pemilih tanggal (bawaan hari ini; tombol bergaya kolom yang menampilkan tanggal dalam bahasa Indonesia, mis. "10 Desember 2026", membuka **Popover berisi komponen Calendar shadcn**; hari setelah hari ini tidak bisa dipilih; memilih tanggal menutup popover dan langsung memuat laporan) + `Muat`, kartu ringkas (Omzet, Transaksi, Laba kotor, Diskon), tabel Per metode bayar, Per kasir, Produk terlaris, dan Shift (selisih kas dengan kata + ikon). Angka uang rata kanan memakai `num`. Bila ada transaksi lokal belum terkirim, tampil catatan "N transaksi di perangkat ini belum terkirim dan belum masuk laporan." Di HP tabel dapat digeser horizontal.

## Barcode otomatis di form produk

Di form tambah/ubah produk, kolom Barcode punya tombol **Buat otomatis** (ikon `Wand2`, tinggi 40px sama dengan kolom) untuk barang tanpa barcode. Dibuat di klien (`lib/barcode.ts`): EAN-13 berawalan `200` (rentang GS1 untuk pemakaian internal toko, tidak bentrok dengan barcode pabrik) + 9 angka acak + 1 angka cek. Dicek terhadap produk di perangkat dan diulang bila kembar; kolom tetap bisa diketik atau dipindai. Server tidak berubah: tetap memvalidasi keunikan (`409`). Stiker barcode bisa dicetak dari angka ini.

## Barang masuk dan impor di halaman Produk (tahap 5b)

Hanya admin dan online; tombol dinonaktifkan saat offline (banner offline sudah ada).
- **Barang masuk**: ikon `PackagePlus` pada tiap baris/kartu produk (nama aksesibel "Barang masuk <nama>") membuka dialog: nama produk + stok sekarang, isian **Jumlah masuk** (wajib, bilangan bulat ≥ 1), **Harga beli baru** (opsional, terisi harga beli saat ini), **Catatan** (opsional). Tombol `Simpan barang masuk` (primer) dan `Batal`, tinggi sama (40px). Sukses: toast "Stok Kopi Susu bertambah 24 (jadi 30)."
- **Impor CSV**: tombol `Impor CSV` (`secondary`, ikon `Upload`) di sebelah `Tambah produk` membuka dialog 3 langkah dalam satu dialog: (1) pilih file `.csv` + tautan **Unduh contoh CSV**; (2) pratinjau: "N produk baru, M diperbarui", daftar galat per baris (nomor baris + pesan; maksimal 20 ditampilkan, sisanya "dan N lainnya"), tombol `Impor N produk` nonaktif bila ada galat; (3) hasil: "N produk ditambahkan, M diperbarui."
- **Format CSV** (diparse di klien, `lib/csv.ts`): baris pertama = judul kolom (tak peka huruf besar/kecil). Kolom: `barcode`*, `nama`*, `harga_jual`*, `kategori`, `satuan`, `harga_beli`, `stok`, `stok_minimum` (alias bahasa Inggris `name`, `sell_price`, `category`, `unit`, `cost_price`, `stock`, `min_stock` diterima). Pemisah `,` atau `;` (terdeteksi dari baris judul; Excel Indonesia memakai `;`), kutip ganda untuk teks berisi pemisah, BOM UTF-8 diabaikan. Angka berupa rupiah bulat: `18000`, `18.000`, atau `Rp 18.000` diterima; **desimal (`18000,50`, `18.5`) ditolak** dengan pesan, bukan dibulatkan diam-diam. Kolom opsional kosong = 0 (`satuan` kosong = `pcs`).
- Pratinjau "baru atau diperbarui" memakai produk lokal (IndexedDB) menurut barcode; angka final ditentukan server.
- Batas 1000 baris per berkas; lebih dari itu ditolak dengan saran membagi file.

## Halaman Pengaturan (tahap 3)

Kartu **Sinkronisasi** (tahap 4): jumlah transaksi belum terkirim dan gagal, tombol "Kirim sekarang", dan daftar transaksi gagal (nomor struk, alasan, tombol "Coba kirim lagi"). Aturan: [offline-sync.md](offline-sync.md#penanganan-failed).

- **Profil toko** (admin, online): nama, alamat, catatan kaki struk → `PUT /api/store`; hasil ditulis ke `meta.store.profile`. Non-admin atau offline: hanya baca, dengan penjelasan.
- **Struk** (per perangkat): lebar kertas 58mm/80mm (`kg.paper`).
- **Tampilan**: tema terang/gelap (sama dengan tombol di header).
- **Perangkat**: menampilkan kode perangkat (`device.code`) untuk membantu pelacakan nomor struk.

## PWA

Manifest dan service worker dikonfigurasi di [vite.config.ts](../../frontend/vite.config.ts): `display: standalone`, `theme_color #b4141e`, ikon dari logo resmi (lihat bagian Logo di bawah): `icon-192.png`, `icon-512.png` (`any`) dan `icon-maskable-192.png`, `icon-maskable-512.png` (`maskable`). Detail offline: [offline-sync.md](offline-sync.md).

## Logo dan ikon (konsep "Struk Kilat")

Sumber aset: folder `Logo-KasirGesit/` (vektor, png, pwa; panduan di `BACA-SAYA.txt`) yang disimpan di mesin pengembang di akar proyek tetapi **tidak ikut git** (ada di `.gitignore`). Salinan yang dipakai aplikasi sudah ada di repositori (dua folder di bawah), jadi build tidak membutuhkannya. **Jangan menggambar ulang logo**; salin dari sumber resmi.
- Warna logo: merah `#B4141E`, teks `#241A1B`; varian latar gelap: merah `#C61F2A`, teks `#F5EDED`, aksen `#FF8A8F`. Huruf: Plus Jakarta Sans ExtraBold.
- `frontend/public/` (root web): `favicon.ico`, `favicon.svg`, `favicon-16/32/48.png`, `apple-touch-icon.png`, `icon-192.png`, `icon-512.png`, `icon-maskable-192.png`, `icon-maskable-512.png`. Disalin dari `Logo-KasirGesit/pwa/`; `manifest.webmanifest` bawaan folder itu **tidak** dipakai karena manifes dibuat `vite-plugin-pwa` (isinya sama: nama, warna, ikon). `<head>` di `index.html` mengikuti `pwa/head.html`.
- `frontend/src/assets/logo/`: `ikon-warna.svg`, `logo-horizontal-warna.svg` (latar terang), `logo-horizontal-latar-gelap.svg` (latar gelap), dipakai lewat komponen `components/pos/Logo.tsx` (`LogoMark`, `LogoWordmark`; tema dipilih otomatis lewat kelas `dark:`).
- Pemakaian: navigasi samping desktop (menggantikan teks "KG") memakai `LogoMark` 40px; halaman Login memakai `LogoWordmark` (tinggi 40px) di atas sapaan.
- **Slogan: "Kasirnya gesit, tokonya laris"** (konstanta `SLOGAN` di `lib/brand.ts`, satu-satunya sumber teks). Tampil di halaman Login tepat di bawah logo (teks `title`, tebal, bukan huruf kapital semua); tidak ada sapaan di bawahnya; juga di `<meta name="description">` index.html dan awal `description` manifest PWA. Tidak ditampilkan di header aplikasi, struk, atau laporan (ruang terbatas dan struk milik toko, bukan Kasirgesit). 
- **Meta SEO** (di `frontend/index.html`, statis): `<title>` "Kasirgesit - Aplikasi Kasir Offline untuk Toko"; `description` = slogan + "Aplikasi kasir (POS) web untuk toko dan minimarket. Tetap bisa berjualan saat internet mati, stok dan laporan otomatis." (<= 160 karakter); `canonical`, Open Graph (`og:type/title/description/url/image/site_name/locale`) dan Twitter card `summary` dengan gambar `icon-512.png`, semuanya memakai domain utama `https://kasirgesit.com`, **bukan** subdomain tertentu (aplikasi dilayani lewat beberapa subdomain, mis. `app.` dan `mart.`; lihat [deployment.md](deployment.md)). Alamat harus absolut dan statis, jadi satu domain utama dipakai untuk semua subdomain. Catatan: aplikasi berada di balik login (SPA), jadi hanya halaman Login yang bisa diindeks; pengaruh SEO terbatas pada pratinjau tautan dan hasil pencarian nama. Bila domain berubah, ubah alamat di index.html. Judul tab lebih panjang dari sebelumnya (nama aplikasi saat dipasang sebagai PWA tetap "KasirGesit" dari manifest); tidak ada `meta keywords` (tidak dipakai mesin pencari).
- Teks alternatif "Kasirgesit" pada logo yang berdiri sendiri; dekoratif (`alt=""`) bila sudah ada teks di sebelahnya.
- Mengganti logo: ambil berkas baru dari sumber resmi, salin ke dua folder di atas (bukan ke `Logo-KasirGesit/`), dan perbarui dokumen ini.

## Laporan stok (tahap 5e)

Di halaman Laporan ada dua tab berbentuk chip (**Penjualan**/**Stok**), tiga baris: (1) chip tab; (2) pintasan **Hari ini / 7 hari / Bulan ini** di kiri, sejajar dengan pemilih Dari, Sampai, dan tombol Muat di kanan (semua tinggi 40px, sejajar di dasar); (3) tombol **Cetak / simpan PDF** dan **Unduh Excel** rata kanan di bawahnya. **Di HP (< 640px):** chip tab membagi lebar sama rata; pintasan menjadi 3 kolom penuh; Dari dan Sampai berdampingan 2 kolom dengan tanggal singkat (mis. "10 Des 2026"); Muat selebar penuh; Cetak dan Unduh berdampingan 2 kolom (label "Cetak PDF"); filter status Stok membagi lebar sama dan kolom cari selebar penuh; halaman tidak boleh bergeser horizontal; judul halaman hanya untuk pembaca layar). Tab: **Penjualan** (isi di atas) dan **Stok** (komponen `StockReport`, chip bersama di `Chips`). Hanya admin, hanya online (data dari `GET /api/reports/stock`). Tab Stok memakai pemilih rentang Dari/Sampai dan pintasan yang sama (rentang hanya untuk kolom Terjual dan Masuk). Isi: kartu ringkas (Produk, Nilai persediaan menurut harga beli, Stok habis, Stok menipis); filter status **Semua / Habis / Menipis** (chip) dan kolom cari nama atau barcode; tabel Produk (nama dengan barcode dan kategori di bawahnya, Status, Stok, Min., Terjual, Masuk, Nilai; di HP dapat digeser horizontal) dengan **badge berkata** Habis (`danger`), Menipis (`warning`), Aman (`success`), selalu dengan ikon. Catatan di layar: "Stok adalah kondisi saat ini. Terjual dan Masuk dihitung pada rentang tanggal." Tombol **Cetak / simpan PDF** (tata letak A4 `.report-print`, memuat seluruh produk dalam filter aktif) dan **Unduh Excel** (`stok-TTTT-BB-HH_sd_TTTT-BB-HH.csv`, `;`, BOM, angka polos, kolom: Barcode, Nama, Kategori, Satuan, Stok, Stok minimum, Status, Harga beli, Harga jual, Nilai persediaan, Terjual, Masuk). Pembuat CSV: `lib/stockReportCsv.ts` (diuji).

## Multi-tenant dan modul (tahap 7)

Rancangan lengkap: [architecture.md](architecture.md#multi-tenant-dan-modul-tahap-7). Bagian ini hanya soal tampilan. **Status:** login, pemilih toko, dan penegakan fitur **Ada (7c)**; halaman owner (Toko, Pengguna) **Ada (7d)**; konsol platform **Ada (7e)**.

### Login
Tiga isian berurutan: **Kode usaha**, **Username**, **Sandi / PIN**. Kode usaha diisi otomatis dari `kg.tenantCode` (login terakhir) dan dikecilkan hurufnya. Pesan salah tetap satu kalimat untuk semua kemungkinan ("Kode usaha, nama pengguna, atau kata sandi salah. Periksa lalu coba masuk lagi."). Pesan tenant ditangguhkan: "Akun usaha Anda ditangguhkan. Hubungi Kasirgesit."

### Pemilih toko (header)
- Tampil **hanya bila pengguna punya lebih dari satu toko**. Berbentuk menu pilihan di tempat nama toko; satu toko = tetap teks biasa.
- Hanya aktif saat online; offline tombolnya nonaktif (judul tombol: "Ganti toko butuh internet."). Berupa tombol ikon toko + nama toko yang membuka daftar (nama, alamat, tanda centang di toko aktif).
- **Di HP (< 640px)** kontrol header (pemilih toko, badge, sinkron, tema, keluar) turun bersama ke baris kedua selebar penuh supaya nama toko tidak terpotong; pengguna satu toko tetap satu baris seperti semula.
- Pindah toko dengan transaksi tertunda di toko lama: dialog konfirmasi tiga pilihan (Kirim dulu / Tetap pindah / Batal), lihat [offline-sync.md](offline-sync.md#ganti-toko). Setelah pindah, seluruh data layar dimuat dari database toko baru.

### Penegakan fitur (modul)
- `frontend/src/lib/features.ts`: katalog kunci (sama dengan backend) dan `hasFeature(key)`; fitur inti selalu `true`. Daftar aktif dari `kg.session` (diperbarui oleh login, `/api/me` saat sesi dimulai, dan tiap `syncNow`). `owner` diperlakukan sama dengan `admin` di UI (`isAdminRole`); label peran: Pemilik, Admin, Kasir.
- Setiap item `NAV` (properti `show`, bukan lagi `adminOnly`) di [AppShell.tsx](../../frontend/src/components/pos/AppShell.tsx) dan rute di [App.tsx](../../frontend/src/App.tsx) boleh punya properti `feature` (selain `adminOnly`). Item yang fiturnya mati **tidak dirender**; rutenya mengarah ke `/`.
- Di dalam halaman: tab **Stok** di Laporan (`reports.stock`), seluruh halaman Laporan (`reports.sales`), tombol **Barang masuk** (`inventory.restock`) dan **Impor CSV** (`inventory.import`) di Produk disembunyikan bila fiturnya mati.
- Menyembunyikan hanyalah kenyamanan; server tetap menolak dengan `403`.

### Halaman owner
- **Toko** (`/toko`): daftar toko (nama, alamat, status Aktif/Nonaktif memakai kata + ikon), tambah, ubah, nonaktifkan. Menonaktifkan memakai dialog konfirmasi dengan `variant="destructive"`. Menampilkan "Toko 2 dari 3" bila ada batas.
- **Pengguna** (`/pengguna`): daftar pengguna tenant, tambah/ubah (nama, username, peran admin/kasir, sandi/PIN, **akses toko** berupa kotak centang per toko), nonaktifkan. Keduanya dibuka dari kartu **Kelola usaha** di halaman Pengaturan (hanya terlihat oleh owner), bukan dari menu utama, supaya menu bawah di HP tetap empat item. Hanya online; tombol aksi nonaktif saat offline. Setelah toko berubah, sesi dimuat ulang (`refreshSession`) agar pemilih toko di header ikut berubah. Kode: `pages/Stores.tsx`, `pages/Users.tsx`.

### Konsol platform (`/platform`)
- Kode: `pages/Platform.tsx`, `lib/platformApi.ts`. `App.tsx` merender konsol di luar `AuthProvider` bila path diawali `/platform`. Rute: `/platform` (daftar) dan `/platform/usaha/:id` (detail). Untuk pengelola Kasirgesit; **tidak memakai Dexie dan tidak offline**. Token disimpan di `kg.platformToken` (terpisah dari `kg.token`), gerbang dan layar login sendiri.
- Daftar tenant (kode, nama, jenis usaha, status, jumlah toko/pengguna), form **Buat tenant** (usaha, toko pertama, owner), halaman detail: ubah nama/status/batas, dan daftar **Modul** berupa sakelar per fitur (fitur inti tampil terkunci aktif). Jenis usaha `restaurant` tampil nonaktif dengan keterangan "Segera hadir".
- **Pengguna aktif (tahap 23: Selesai).** Daftar tenant menampilkan "N pengguna aktif" (bukan semua pengguna). Halaman detail menampilkan "N dari M pengguna aktif" (batas dihitung dari pengguna aktif) beserta rincian per peran ("Owner 1, Admin 2, Kasir 4") dan kartu **Pengguna**: tabel Nama, Nama pengguna, Peran (teks), Status (badge Aktif/Nonaktif dengan ikon) dan tombol **Reset sandi** per baris (`secondary`, ikon `KeyRound`, nonaktif untuk pengguna nonaktif). Tombol membuka `ConfirmDialog` ("Atur ulang sandi <nama>? Sandi lama tidak berlaku lagi dan semua sesi <nama> di perangkat mana pun keluar. Sandi sementara baru ditampilkan sekali."). Setelah berhasil, dialog hasil menampilkan sandi sementara dalam kotak `num` dengan tombol **Salin**, nama pengguna dan peran, dan catatan: "Sandi ini hanya tampil sekali. Berikan ke pengguna lewat jalur yang aman, lalu minta mereka menggantinya di Pengaturan." Dialog hasil tidak menutup karena klik di luar; sandi dibuang dari memori saat ditutup. Kontrak: [api.md](api.md#post-apiplatformtenantsidusersuser_idreset-password-tahap-23). Halaman Log aktivitas milik owner menampilkan pelaku bertanda peran `platform` sebagai "Pengelola Kasirgesit (Pengelola platform)", bukan "Pengguna dihapus". Kode: `lib/platformUsers.ts` (rincian per peran, kalimat peringatan; diuji).
- Menangguhkan tenant memakai dialog konfirmasi `variant="destructive"` yang menyebut dampak ("Semua pengguna usaha ini tidak bisa masuk atau mengirim transaksi").

## Pembelian: supplier dan PO (tahap 8: Selesai)

Rute `/pembelian`, menu **Pembelian** (ikon `Truck`) hanya untuk admin/owner **dan** tenant yang modul `purchasing`-nya aktif (`FEATURE.purchasing` di `lib/features.ts`); rute lain mengarahkan ke `/`. Hanya online: offline menampilkan kartu "Pembelian butuh internet. Sambungkan lalu muat ulang." Dua tab berbentuk chip (komponen `Chips`): **Pesanan** dan **Supplier**. Komponen `Chips` di HP (< 640px): 1 sampai 3 pilihan membagi lebar sama rata dalam satu baris; 4 pilihan dalam 2 kolom dan 5 atau lebih dalam 3 kolom, semua chip berukuran sama dengan jarak sama dan rata kiri-kanan (mis. filter status PO menjadi 2 baris x 3 kolom). Di HP komponen selalu selebar wadahnya (`max-sm:w-full`), jadi tidak menempel di kiri walau diletakkan langsung di baris flex. Di layar lebar membungkus biasa. Berlaku untuk semua pemakai `Chips`. Kode: `pages/Purchasing.tsx`, `components/pos/{SupplierForm,PurchaseOrderForm,PurchaseOrderSheet,ReceiveDialog}.tsx`, `lib/purchasing.ts` (tipe, label status, hitung total, validasi; diuji).

**Tab Pesanan.** Baris atas: chip filter status (Semua, Draf, Dipesan, Sebagian, Diterima, Dibatalkan), kolom cari (nomor PO atau supplier), tombol utama **Buat PO** (40px). Tabel: No. PO, Supplier, Status, Dibuat, Perkiraan tiba, Diterima (`diterima/dipesan`), Total (rata kanan, `num`); di HP dapat digeser horizontal. Klik baris membuka **detail** (Sheet). Badge status selalu kata + ikon: Draf `info`, Dipesan `info`, Sebagian `warning`, Diterima `success`, Dibatalkan `danger`. Keadaan kosong: "Belum ada pesanan pembelian. Tekan Buat PO untuk memesan barang ke supplier."

**Form PO** (Sheet, dipakai untuk buat dan ubah draf): Supplier (Select, hanya yang aktif; bila belum ada supplier, tautan "Tambah supplier di tab Supplier"), Perkiraan tiba (`DatePicker`, opsional, bisa dikosongkan), Catatan, lalu **daftar barang**: kolom cari produk (nama atau barcode, dari data produk lokal, maks 8 hasil; produk yang sudah ada di PO tidak muncul lagi), tiap baris menampilkan nama + barcode, Jumlah (angka bulat), Harga beli (`RupiahInput`, terisi harga beli produk saat ditambahkan), subtotal, dan tombol ikon "Hapus baris". **Total** tampil di bawah. Tombol **Simpan draf**. Error dari server ditampilkan apa adanya (sudah berbahasa Indonesia).

**Detail PO** (Sheet): nomor + badge status, supplier (dengan telepon), tanggal dibuat/dipesan, perkiraan tiba, catatan, tabel barang (Dipesan, Diterima, Harga, Subtotal) dan Total. Aksi menurut status (satu tombol utama per area):
- `draft`: **Pesan ke supplier** (utama), Ubah, Batalkan PO.
- `ordered`: **Terima barang** (utama), Cetak PO, Batalkan PO.
- `partial`: **Terima barang** (utama), Selesaikan (sisa tidak datang), Cetak PO.
- `received`, `cancelled`: Cetak PO saja.
**Batalkan PO** dan **Selesaikan** adalah aksi tak terbalik: tombol `variant="destructive"` (bergaris) dengan ikon + kata kerja, memakai `ConfirmDialog` yang menjelaskan akibatnya.

**Dialog Terima barang:** daftar baris yang masih ada sisanya, tiap baris punya kolom jumlah diterima (awal = sisa, 0 sampai sisa) dan keterangan "Harga beli produk menjadi Rp X". Catatan opsional. Tombol **Terima barang** nonaktif selama proses dan bila semua jumlah 0. Setelah berhasil: toast "Barang diterima. Stok diperbarui.", detail PO diperbarui, dan sinkronisasi dipicu agar stok lokal ikut naik.

**Cetak PO:** `window.print()` dengan tata letak A4 `.report-print` (nama toko dan alamat, "Pesanan pembelian", nomor, tanggal, perkiraan tiba, supplier beserta alamat/telepon, tabel No/Produk/Jumlah/Satuan/Harga/Jumlah, total, catatan). Menyembunyikan elemen layar lewat `@media print` seperti laporan.

**Tab Supplier.** Tombol **Tambah supplier**, kolom cari, tabel (Nama, Telepon, Alamat, Status: badge Aktif `success` / Nonaktif `warning` dengan kata + ikon). Klik baris membuka dialog `SupplierForm` (Nama*, Telepon, Alamat, Catatan, sakelar Aktif). Dialog ubah memuat tombol **Hapus supplier** (`destructive`, ikon, konfirmasi); pesan `409` dari server (masih punya PO terbuka) ditampilkan di dalam dialog.

Tinggi tombol 40px (48px tidak dipakai di halaman admin), sama dalam satu baris/grup. Di HP (< 640px): tab dan filter membagi lebar, tombol aksi detail PO selebar layar dan bertumpuk (satu utama di atas), tabel digeser horizontal, halaman tidak boleh bergeser horizontal.

## Stok opname (tahap 10: Selesai)

Rute `/opname`, menu **Opname** (ikon `ClipboardCheck`; label pendek agar muat di bar bawah 6 item) hanya untuk admin/owner **dan** tenant yang modul `inventory.opname`-nya aktif (`FEATURE.opname` di `lib/features.ts`); rute lain mengarahkan ke `/`. Hanya online: offline menampilkan kartu "Stok opname butuh internet. Sambungkan lalu muat ulang." (bila sheet sedang terbuka, sheet tetap tampil dan menampilkan pesan offline sendiri). Kode: `pages/StockOpname.tsx`, `components/pos/{OpnameSheet,OpnameStatusBadge}.tsx`, `lib/opname.ts` (tipe, label status, selisih, ringkasan, validasi; diuji).

**Daftar sesi.** Chip filter status (Semua, Draf, Selesai, Dibatalkan), tombol utama **Mulai opname** (40px); bila sudah ada draf, tombol menjadi **Lanjutkan OP-…** dan membuka draf itu. Tabel: No. opname, Status, Dibuat, Produk dihitung, Selisih qty, Selisih nilai (rata kanan, `num`); di HP dapat digeser horizontal. Badge status kata + ikon: Draf `info`, Selesai `success`, Dibatalkan `danger`. Keadaan kosong: "Belum ada stok opname. Tekan Mulai opname untuk mencocokkan stok fisik dengan sistem."

**Detail/hitung (Sheet, `OpnameSheet`).**
- **Peringatan** (kotak `role="alert"` berwarna `warning-soft`, bukan komponen alert terpisah) di atas bila outbox perangkat ini punya transaksi `pending`/`failed`: "Masih ada N transaksi yang belum terkirim. Kirim dulu agar stok sistem akurat, dan minta kasir lain melakukan hal yang sama sebelum menghitung." Disertai tombol **Kirim sekarang**.
- Kolom cari/scan (F2): nama atau barcode dari data produk lokal (memakai `searchProducts` dari `lib/purchasing.ts`). `Enter` pada barcode yang persis cocok langsung menambah baris dan memindahkan fokus ke kolom jumlah fisik.
- Tabel baris: Produk (nama + barcode), Stok sistem, Jumlah fisik (input angka bulat), Selisih, Nilai. Selisih selalu kata + tanda: "+3 lebih", "−2 kurang", "Sesuai". Produk yang baru dipilih muncul di atas dengan keterangan "belum disimpan" dan fokus langsung ke kolom jumlah fisik (isinya terpilih semua saat difokus). Jumlah fisik disimpan per baris saat `Enter` atau kehilangan fokus (`PUT items`), lalu fokus kembali ke kolom scan; isian kosong atau tidak valid dikembalikan ke nilai semula. Hitungan tersimpan diurutkan terbaru di atas. Tombol ikon **Hapus baris**. Selama menyimpan, baris dinonaktifkan. Di HP (< 640px) kolom Stok sistem dan Nilai disembunyikan; stok sistem tampil di bawah nama produk.
- Ringkasan di bawah: jumlah produk dihitung, berapa kurang/lebih/sesuai, total selisih qty dan nilai.
- Aksi (hanya `draft`): **Selesaikan opname** (tombol utama; `ConfirmDialog` berisi ringkasan dan "Stok sistem akan disesuaikan dan tidak bisa dibatalkan"), **Batalkan opname** (`variant="destructive"` bergaris + ikon + kata kerja + konfirmasi), **Cetak lembar hitung**. Opname `completed`/`cancelled` tampil baca-saja.
- Offline: tombol simpan/selesaikan nonaktif dengan pesan "Anda sedang offline. Opname butuh internet; sambungkan lalu coba lagi."
- Setelah selesai: toast "Opname selesai. Stok diperbarui.", detail diperbarui, dan sinkronisasi dipicu agar stok lokal ikut berubah.

**Cetak lembar hitung:** `window.print()` dengan tata letak A4 `.report-print` seperti Cetak PO: nama toko, "Lembar hitung stok", tanggal, daftar produk dari data lokal (bisa disaring kategori) dengan kolom Barcode, Produk, Satuan, dan kolom Jumlah fisik dikosongkan untuk ditulis tangan. Tidak memuat stok sistem (agar penghitung tidak terpengaruh).

**Laporan stok:** tab Stok mendapat kolom "Penyesuaian" (`adjustment_qty`, bertanda) di tabel dan di unduhan Excel/CSV (`lib/stockReportCsv.ts`).

Tinggi tombol 40px, sama dalam satu baris/grup. Di HP (< 640px): sheet penuh lebar, tombol aksi selebar layar dan bertumpuk (satu utama di atas), halaman tidak boleh bergeser horizontal.

## Log aktivitas (tahap 15)
Halaman `/aktivitas`, **owner saja** (rute dijaga seperti `/pengguna`; tautan "Log aktivitas" di kartu "Kelola usaha" pada Pengaturan, bukan menu utama). Online saja (offline: pesan "Anda sedang offline. Log aktivitas butuh internet."). Filter: tindakan (daftar pilihan berlabel Indonesia), pengguna, toko, dari dan sampai tanggal. Tabel: Waktu, Pengguna (nama + peran), Tindakan (teks), Keterangan (`summary`); di HP tiap baris jadi kartu. Paging 50 per halaman (Sebelumnya/Berikutnya). Hanya baca; tidak ada tombol ubah atau hapus. Tahap 18: keterangan di bawah judul "Log disimpan N hari (sekitar N bulan); catatan lebih lama dihapus otomatis. Unduh CSV bila perlu arsip." (dari `retention_days`; bila 0: "Log disimpan tanpa batas waktu.") dan tombol `secondary` "Unduh CSV" (ikon `Download`, tinggi 40px) yang mengunduh dengan filter yang sedang dipakai; galat 422 (terlalu banyak) ditampilkan sebagai pesan di atas tabel.

## Ganti sandi (tahap 12)
Kartu "Ganti sandi" di halaman Pengaturan, untuk semua peran. Tiga kolom (`type="password"`, `autocomplete` current-password/new-password): Sandi saat ini, Sandi baru, Ulangi sandi baru; label "PIN" untuk kasir. Tombol "Simpan sandi baru" (ikon `KeyRound`, tinggi 40px). Validasi klien: panjang minimal, ulangan sama, beda dari lama. Offline: kolom dan tombol nonaktif dengan keterangan "Anda sedang offline. Ganti sandi butuh internet." Berhasil: token baru dari server disimpan (perangkat ini tetap masuk, perangkat lain keluar), toast "Sandi diperbarui. Perangkat lain harus masuk lagi.", kolom dikosongkan, hash login offline diperbarui. Di bawah form: tombol `secondary` "Keluar dari semua perangkat lain" (ikon `LogOut`) dengan `ConfirmDialog` ("Semua perangkat lain yang sedang masuk akan keluar dan harus memasukkan sandi lagi. Perangkat ini tetap masuk."), memanggil `POST /api/auth/logout-all`.

## Masa aktif langganan (tahap 24)

- **Banner** `SubscriptionBanner` di [AppShell.tsx](../../frontend/src/components/pos/AppShell.tsx), untuk semua peran: **kuning** (`bg-warning-soft text-warning` + ikon) dari H-7 sampai hari berakhir: "Langganan berakhir {tanggal} (H-n / hari ini / besok). Hubungi Kasirgesit untuk perpanjangan."; **merah** pada masa tenggang: "Langganan sudah berakhir. Masih bisa dipakai sampai {tanggal+3}. Hubungi Kasirgesit.". Dihitung dari `session.subscription` dan tanggal perangkat (`lib/subscription.ts`), jadi muncul juga saat offline.
- **Konsol platform:** kartu **Langganan** di halaman tenant: pilih paket (Tanpa batas/Bulanan/Tahunan) dan tanggal mulai; tanggal berakhir terisi otomatis (mulai + 1 bulan/1 tahun - 1 hari) tetapi bisa diubah; tombol **Perpanjang** menambah satu periode. Daftar tenant memberi lencana kata+ikon: kuning "Berakhir dalam N hari", merah "Masa tenggang"/"Langganan habis".

## Barang rusak/kedaluwarsa (tahap 22: Selesai)
Modul `inventory.writeoff` (`FEATURE.writeoff`). Dua sisi: **lapor** (semua peran) dan **setujui** (admin).

**Lapor (halaman Produk).** Tombol **Lapor rusak/kedaluwarsa** (40px; selebar layar di HP, sama dengan kolom cari) di baris aksi halaman Produk, terlihat bila modul aktif. Membuka Sheet `WriteoffReportForm`: cari produk lokal (`searchProducts`), **Jumlah** (1 sampai 9999; stok lokal hanya petunjuk), **Alasan** (Select: Rusak, Kedaluwarsa, Lainnya), Catatan (opsional). Petunjuk di atas form: "Bila supplier mau menerima barang ini, minta admin membuat Retur ke supplier." Simpan menulis ke antrean `writeoffQueue` (offline pun bisa), toast "Laporan disimpan. Stok berkurang setelah admin menyetujui.", dan memicu `syncNow()`. Di bawah tombol: daftar **Laporan saya di perangkat ini** (produk, jumlah, alasan, waktu, status sebagai kata + ikon: Menunggu kirim / Terkirim ke admin / Ditolak server dengan pesannya; yang gagal bisa dihapus lewat tombol destructive + konfirmasi).

**Admin: halaman `/rusak`** (menu "Rusak", ikon `PackageX`; admin saja, modul aktif, online; offline menampilkan pesan seperti halaman Pembelian). Chip **Menunggu (n) / Disetujui / Ditolak / Semua** dan kolom cari. Tabel: No., Produk, Jumlah, Alasan (teks), Pelapor, Dilaporkan, Status (badge berkata + ikon), Nilai kerugian (rata kanan, `num`). Klik baris membuka Sheet detail: untuk `pending` ada **Setujui** (jumlah bisa dikurangi; `ConfirmDialog` meringkas "Stok X berkurang N, kerugian Rp ...") dan **Tolak** (`variant="destructive"` bergaris + ikon + catatan wajib + konfirmasi); untuk yang sudah diputuskan, baca-saja. Tombol **Catat barang rusak** (admin) memakai form yang sama tetapi langsung disetujui (`POST /api/writeoffs`). Setelah menyetujui, `syncNow()` agar stok lokal ikut turun. Menu "Rusak" ditambahkan ke daftar menu admin yang sama seperti Pembelian, Retur, dan Opname; di HP bilah menu bawah bisa digeser ke samping (lihat Tata letak dan responsif).

**Laporan.** Tab Penjualan: kartu **Kerugian barang rusak** dan **Laba setelah kerugian**, kolom kerugian per hari, di cetak dan Excel. Tab Stok: kolom **Rusak/kedaluwarsa** (`writeoff_qty`), kartu ringkasan per alasan (jumlah laporan, barang, nilai), di cetak dan Excel. Label log aktivitas: "Lapor barang rusak", "Setujui barang rusak", "Tolak barang rusak".

## Retur ke supplier (tahap 21: Selesai)

Tab ketiga **Retur** di halaman Pembelian (`/pembelian`, chip "Pesanan / Supplier / Retur"); tanpa rute atau menu baru, mengikuti izin Pembelian (admin/owner dan modul `purchasing`). Hanya online (kartu "Pembelian butuh internet" yang sudah ada). Kode: `pages/Purchasing.tsx` (tab), `components/pos/{SupplierReturnForm,SupplierReturnSheet}.tsx`, `lib/supplierReturn.ts` (tipe, label, validasi, total; diuji).

**Daftar.** Tombol utama **Buat retur** (40px) dan kolom cari (nomor retur, referensi, atau supplier). Tabel: No. retur, Supplier, Tanggal, Barang (jumlah jenis), Jumlah (pcs), Penyelesaian (teks), Nilai (rata kanan, `num`); di HP dapat digeser horizontal. Klik baris membuka detail. Keadaan kosong: "Belum ada retur ke supplier. Tekan Buat retur untuk mengembalikan barang rusak atau salah kirim."

**Buat retur (Sheet `SupplierReturnForm`).** Supplier (Select; supplier nonaktif tampil "(nonaktif)" dan tetap boleh), **Penyelesaian** (Select: Uang kembali, Potong tagihan, Tukar barang), **Nomor PO atau faktur** (opsional), Catatan (opsional). Cari produk (nama atau barcode) dari data lokal; tiap produk ditambahkan sebagai baris berisi nama, barcode, "stok N", **Jumlah** (1 sampai stok; produk berstok 0 tidak bisa ditambahkan dan diberi keterangan) dan **Alasan** (Select: Rusak, Kedaluwarsa, Salah kirim, Lainnya), nilai baris = jumlah x harga beli lokal sebagai **pratinjau** (angka resmi dari server). **Total** tampil besar. Tombol **Simpan retur** nonaktif selama proses; `ConfirmDialog` meringkas supplier, jumlah barang, dan nilai ("Stok akan berkurang dan retur tidak bisa diubah"). `id` retur dibuat saat form dibuka dan dipakai ulang bila dikirim lagi. Setelah berhasil: toast "Retur <nomor> disimpan. Stok sudah dikurangi.", detail terbuka, dan sinkronisasi dipicu agar stok lokal ikut turun.

**Detail (Sheet `SupplierReturnSheet`, baca-saja).** Nomor, tanggal, supplier, penyelesaian, referensi, catatan, dibuat oleh, tabel barang (jumlah, harga beli, nilai, alasan sebagai teks), total, dan tombol **Cetak bukti retur** (`window.print()` A4 `.report-print`: nama toko, "Bukti retur ke supplier", nomor, supplier, tabel barang, total, kolom tanda tangan penerima).

**Laporan stok.** Tab Stok di halaman Laporan mendapat kolom **Retur supplier** (`supplier_return_qty`), juga di Excel/CSV. Ringkasan retur supplier pada rentang (`supplier_returns`): satu kartu **Retur ke supplier** (nilai, dengan keterangan "N retur, M barang") di bawah kartu ringkas, dan tabel kecil per penyelesaian (Uang kembali, Potong tagihan, Tukar barang: jumlah retur dan nilai) yang hanya tampil bila ada retur. Juga di cetak (bagian Ringkasan) dan Excel (baris "Retur ke supplier: jumlah, barang, nilai" dan satu baris per penyelesaian di kepala berkas).

Tinggi tombol 40px, sama dalam satu baris/grup. Di HP (< 640px): sheet penuh lebar, tombol aksi selebar layar dan bertumpuk, tanpa geser horizontal.

## Retur penjualan (tahap 11: Selesai)

Rute `/retur`, menu **Retur** (ikon `Undo2`; bar bawah HP kini 7 item untuk admin dengan semua modul, tiap item minimal 44px) hanya untuk admin/owner **dan** tenant yang modul `sales.returns`-nya aktif (`FEATURE.returns` di `lib/features.ts`); rute lain mengarahkan ke `/`. Hanya online: offline menampilkan kartu "Retur butuh internet. Sambungkan lalu muat ulang." (formulir atau detail yang sedang terbuka tetap tampil). Kode: `pages/Returns.tsx`, `components/pos/{ReturnForm,ReturnSheet}.tsx`, `lib/returns.ts` (tipe, hitung nilai retur, validasi; diuji).

**Daftar retur.** Kolom cari (nomor retur atau struk), tombol utama **Buat retur** (40px). Tabel: No. retur, Struk asal, Tanggal, Metode, Jumlah barang, Nilai (rata kanan, `num`); di HP dapat digeser horizontal. Klik baris membuka **detail** (Sheet, baca-saja) dengan tombol **Cetak bukti retur** (`window.print()` A4 `.report-print`: nama toko, "Bukti retur", nomor, tanggal, struk asal, tabel barang dengan keterangan Masuk stok / Rusak, total dikembalikan dan metodenya). Keadaan kosong: "Belum ada retur. Tekan Buat retur untuk mengembalikan barang dari sebuah struk."

**Buat retur (Sheet `ReturnForm`, dua langkah).**
1. **Cari struk:** kolom cari nomor struk (debounce), daftar hasil (nomor, tanggal, kasir, total, badge "Sudah diretur semua" bila `fully_returned`, kata + ikon). Struk yang sudah diretur seluruhnya tidak bisa dipilih. Catatan: "Struk yang masih belum terkirim dari kasir tidak muncul. Kirim dulu dari perangkat kasir."
2. **Pilih barang:** ringkasan struk (nomor, tanggal, kasir, metode bayar, total) lalu daftar barang: nama + barcode, "dibeli N, sudah diretur M", kolom jumlah retur (tombol kurang/tambah, 0 sampai sisa; barang tanpa sisa tidak bisa diisi dan diberi badge "Sudah habis diretur") dan sakelar **Masuk stok** (bawaan nyala; mati = barang rusak, stok tidak bertambah). **Alasan** (opsional). Bila metode bayar tunai: pilihan **Kas keluar dari shift** (daftar `GET /shifts/open`, bawaan shift terbuka terbaru; opsi "Tidak dibebankan ke shift"). **Total dikembalikan** tampil besar dengan metodenya ("Kembalikan Rp 18.000 secara tunai"), dihitung klien dengan rumus yang sama dengan server (`lib/returns.ts`, BigInt) hanya sebagai pratinjau; angka resmi dari server. Tombol **Proses retur** nonaktif bila tidak ada jumlah > 0 dan selama proses; `ConfirmDialog` meringkas barang dan nilai sebelum disimpan (aksi tak terbalik). `id` retur dibuat saat langkah 2 dibuka dan dipakai ulang bila dikirim lagi. Setelah berhasil: toast "Retur disimpan. Kembalikan Rp X kepada pelanggan.", detail retur terbuka, dan sinkronisasi dipicu agar stok lokal ikut naik.

**Laporan.** Halaman Laporan (tab Penjualan) menampilkan baris kartu tambahan bila ada retur pada rentang: **Retur** (jumlah dan nilai), **Omzet bersih**, **Laba bersih**; tabel per hari mendapat kolom Retur; tabel shift mendapat kolom **Retur tunai** dan selisih sudah memperhitungkannya; blok "Retur per metode bayar". Cetak dan Excel memuat angka yang sama. Tab Stok mendapat kolom **Retur** (`return_qty`).

Tinggi tombol 40px, sama dalam satu baris/grup. Di HP (< 640px): sheet penuh lebar, tombol aksi selebar layar dan bertumpuk (satu utama di atas), halaman tidak boleh bergeser horizontal.
