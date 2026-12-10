package features

import (
	"slices"
	"testing"
)

func TestCatalogKeysUniqueAndPresetsValid(t *testing.T) {
	seen := map[string]bool{}
	for _, f := range Catalog {
		if seen[f.Key] {
			t.Fatalf("kunci ganda: %s", f.Key)
		}
		seen[f.Key] = true
	}
	for bt, keys := range Presets {
		for _, k := range keys {
			if !IsModule(k) {
				t.Errorf("preset %s memuat %q yang bukan modul sah", bt, k)
			}
		}
	}
}

func TestModulesFilterAndOrder(t *testing.T) {
	got := Modules([]string{ReportsStock, "pos.cashier", "tidak.ada", InventoryRestock, ReportsStock})
	want := []string{InventoryRestock, ReportsStock}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	if Modules(nil) == nil {
		t.Fatal("harus larik kosong, bukan nil")
	}
}

func TestCoreAndSelectable(t *testing.T) {
	if !IsCore(POSCashier) || IsCore(ReportsSales) || IsModule(POSCashier) || !IsModule(ReportsSales) {
		t.Fatal("klasifikasi inti/modul salah")
	}
	if !Selectable(BusinessRetail) || Selectable(BusinessRestaurant) || Selectable("x") {
		t.Fatal("hanya retail yang boleh dipilih")
	}
	p := Preset(BusinessRetail)
	p[0] = "diubah"
	if Preset(BusinessRetail)[0] == "diubah" {
		t.Fatal("Preset harus mengembalikan salinan")
	}
}
