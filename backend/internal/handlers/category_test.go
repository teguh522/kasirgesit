package handlers

import (
	"net/http"
	"testing"

	"kasirgesit/internal/models"
)

func (e *env) createProduct(token string, body map[string]any) (int, map[string]any) {
	return e.productAPI("POST", "/api/products", "POST /api/products", token, body,
		func(p *Product) http.HandlerFunc { return p.Create })
}

func TestCleanCategory(t *testing.T) {
	for in, want := range map[string]string{"  Makanan  ": "Makanan", "Minuman   Dingin": "Minuman Dingin", "": "", "\t\n": ""} {
		if got := cleanCategory(in); got != want {
			t.Errorf("cleanCategory(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestProductCategory_FollowsExistingSpelling(t *testing.T) {
	e := newEnv(t)
	admin := e.token(e.admin, models.RoleAdmin, 1)
	mk := func(barcode, cat string) string {
		code, out := e.createProduct(admin, map[string]any{"barcode": barcode, "name": "P" + barcode, "category": cat, "sell_price": 1000})
		if code != 201 {
			t.Fatalf("create %s: %d %v", barcode, code, out)
		}
		return out["category"].(string)
	}
	if got := mk("c1", "  Makanan "); got != "Makanan" {
		t.Fatalf("pertama: %q", got)
	}
	if got := mk("c2", "makanan"); got != "Makanan" {
		t.Fatalf("beda huruf harus mengikuti ejaan yang ada: %q", got)
	}
	if got := mk("c3", "MAKANAN  "); got != "Makanan" {
		t.Fatalf("huruf besar: %q", got)
	}
	if got := mk("c4", "Minuman  Dingin"); got != "Minuman Dingin" {
		t.Fatalf("spasi ganda: %q", got)
	}
	if got := mk("c5", ""); got != "" {
		t.Fatalf("kosong tetap kosong: %q", got)
	}
	// toko lain tidak memengaruhi ejaan
	other := e.token(e.admin, models.RoleAdmin, 2)
	code, out := e.createProduct(other, map[string]any{"barcode": "c9", "name": "X", "category": "makanan", "sell_price": 1})
	if code == 201 && out["category"] != "makanan" {
		t.Fatalf("toko lain: %v", out["category"])
	}
}

func TestImport_UnifiesCategories(t *testing.T) {
	e := newEnv(t)
	admin := e.token(e.admin, models.RoleAdmin, 1)
	e.createProduct(admin, map[string]any{"barcode": "k1", "name": "A", "category": "Snack", "sell_price": 1})
	r := func(b, c string) map[string]any {
		x := row(b, "N"+b, 1000, 1)
		x["category"] = c
		return x
	}
	code, out := e.importRows(admin, []map[string]any{r("i1", "snack"), r("i2", "Roti  Manis"), r("i3", "roti manis")})
	if code != 200 {
		t.Fatalf("%d %v", code, out)
	}
	want := map[string]string{"i1": "Snack", "i2": "Roti Manis", "i3": "Roti Manis"}
	for b, c := range want {
		var p models.Product
		e.db.First(&p, "barcode = ? AND store_id = 1", b)
		if p.Category != c {
			t.Errorf("%s: %q, want %q", b, p.Category, c)
		}
	}
}
