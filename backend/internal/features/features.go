// Package features berisi katalog fitur/modul dan preset per jenis usaha.
// Katalog ada di kode (bukan database); kunci yang sama dipakai frontend (lib/features.ts).
package features

import (
	"slices"
)

// Kunci fitur inti (selalu aktif, tidak disimpan di database).
const (
	POSCashier      = "pos.cashier"
	CatalogProducts = "catalog.products"
	Shift           = "shift"
	Settings        = "settings"
	Sync            = "sync"
)

// Kunci modul (bisa dimatikan per tenant).
const (
	InventoryRestock  = "inventory.restock"
	InventoryImport   = "inventory.import"
	ReportsSales      = "reports.sales"
	ReportsStock      = "reports.stock"
	Purchasing        = "purchasing"
	InventoryOpname   = "inventory.opname"
	SalesReturns      = "sales.returns"
	InventoryWriteoff = "inventory.writeoff"
)

const (
	BusinessRetail     = "retail"
	BusinessRestaurant = "restaurant"
)

type Feature struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Group       string `json:"group"`
	Core        bool   `json:"core"`
}

// Catalog: urutan tampil di konsol platform.
var Catalog = []Feature{
	{POSCashier, "Kasir", "Layar kasir, bayar, dan cetak struk.", "Inti", true},
	{CatalogProducts, "Produk", "Daftar dan pengelolaan produk.", "Inti", true},
	{Shift, "Shift kasir", "Buka dan tutup shift, selisih kas.", "Inti", true},
	{Settings, "Pengaturan", "Profil toko dan pengaturan perangkat.", "Inti", true},
	{Sync, "Sinkronisasi", "Kirim transaksi dan tarik produk.", "Inti", true},
	{InventoryRestock, "Barang masuk", "Tambah stok produk dan catat harga beli.", "Stok", false},
	{InventoryImport, "Impor produk (CSV)", "Tambah atau perbarui produk dari file CSV.", "Stok", false},
	{Purchasing, "Pembelian (supplier dan PO)", "Data supplier, pesanan pembelian, dan penerimaan barang yang menambah stok.", "Stok", false},
	{InventoryOpname, "Stok opname", "Hitung stok fisik dan sesuaikan stok sistem.", "Stok", false},
	{InventoryWriteoff, "Barang rusak/kedaluwarsa", "Kasir melaporkan barang rusak atau kedaluwarsa, admin menyetujui pengeluarannya dari stok sebagai kerugian.", "Stok", false},
	{SalesReturns, "Retur penjualan", "Kembalikan barang dari struk yang sudah terjual, sesuaikan stok dan laporan.", "Penjualan", false},
	{ReportsSales, "Laporan penjualan", "Omzet, laba kotor, per metode bayar, per kasir, dan produk terlaris.", "Laporan", false},
	{ReportsStock, "Laporan stok", "Stok saat ini, nilai persediaan, dan pergerakan stok.", "Laporan", false},
}

// Presets: modul yang aktif saat tenant dibuat, menurut jenis usaha.
// restaurant sengaja kosong dan belum bisa dipilih (lihat Selectable).
var Presets = map[string][]string{
	BusinessRetail:     {InventoryRestock, InventoryImport, Purchasing, InventoryOpname, InventoryWriteoff, SalesReturns, ReportsSales, ReportsStock},
	BusinessRestaurant: {},
}

// Selectable: jenis usaha yang boleh dipilih saat membuat tenant.
func Selectable(businessType string) bool { return businessType == BusinessRetail }

// IsCore: fitur inti selalu aktif.
func IsCore(key string) bool {
	for _, f := range Catalog {
		if f.Key == key {
			return f.Core
		}
	}
	return false
}

// IsModule: kunci modul yang sah (ada di katalog dan bukan inti).
func IsModule(key string) bool {
	for _, f := range Catalog {
		if f.Key == key {
			return !f.Core
		}
	}
	return false
}

// Preset mengembalikan salinan modul bawaan jenis usaha (nil bila jenis tidak dikenal).
func Preset(businessType string) []string {
	p, ok := Presets[businessType]
	if !ok {
		return nil
	}
	return slices.Clone(p)
}

// Modules menyaring dan mengurutkan menurut katalog: hanya kunci modul yang sah, tanpa duplikat.
func Modules(keys []string) []string {
	out := []string{}
	for _, f := range Catalog {
		if !f.Core && slices.Contains(keys, f.Key) {
			out = append(out, f.Key)
		}
	}
	return out
}
