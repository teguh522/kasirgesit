package tenancy_test

import (
	"errors"
	"slices"
	"testing"

	"kasirgesit/internal/features"
	"kasirgesit/internal/models"
	"kasirgesit/internal/tenancy"
	"kasirgesit/internal/testutil"
)

func newTenant(code string) tenancy.NewTenant {
	return tenancy.NewTenant{
		Code: code, Name: "Usaha " + code, BusinessType: features.BusinessRetail,
		OwnerUsername: "Owner", OwnerName: "Pemilik", OwnerPassword: "rahasia123", MaxStores: 2, MaxUsers: 5,
	}
}

func TestCreateTenant_Validation(t *testing.T) {
	db := testutil.Open(t, true)
	cases := map[string]func(*tenancy.NewTenant){
		"kode pendek":      func(n *tenancy.NewTenant) { n.Code = "ab" },
		"kode huruf besar": func(n *tenancy.NewTenant) { n.Code = "Ab_c" },
		"tanpa nama":       func(n *tenancy.NewTenant) { n.Name = " " },
		"restoran":         func(n *tenancy.NewTenant) { n.BusinessType = features.BusinessRestaurant },
		"sandi pendek":     func(n *tenancy.NewTenant) { n.OwnerPassword = "1234567" },
		"tanpa owner":      func(n *tenancy.NewTenant) { n.OwnerUsername = "" },
		"batas minus":      func(n *tenancy.NewTenant) { n.MaxStores = -1 },
	}
	for name, mut := range cases {
		in := newTenant("usaha-x")
		mut(&in)
		_, _, _, err := tenancy.CreateTenant(db, in)
		var ve tenancy.ValidationError
		if !errors.As(err, &ve) {
			t.Errorf("%s: err = %v, want ValidationError", name, err)
		}
	}
	var n int64
	db.Model(&models.Tenant{}).Count(&n)
	if n != 0 {
		t.Fatalf("validasi gagal tidak boleh meninggalkan data, tenants = %d", n)
	}
}

func TestCreateTenant_CreatesStoreOwnerAndPresetFeatures(t *testing.T) {
	db := testutil.Open(t, true)
	tn, st, ow, err := tenancy.CreateTenant(db, newTenant("Toko-Satu"))
	if err != nil {
		t.Fatal(err)
	}
	if tn.Code != "toko-satu" || st.TenantID != tn.ID || !st.Active || st.Name != tn.Name {
		t.Fatalf("tenant/toko: %+v %+v", tn, st)
	}
	if ow.Role != models.RoleOwner || ow.Username != "owner" || ow.TenantID != tn.ID || ow.PasswordHash == "rahasia123" {
		t.Fatalf("owner: %+v", ow)
	}
	if tn.MaxStores != 2 || tn.MaxUsers != 5 {
		t.Fatalf("batas: %+v", tn)
	}
	got, err := tenancy.Features(db, tn.ID)
	if err != nil || !slices.Equal(got, features.Preset(features.BusinessRetail)) {
		t.Fatalf("fitur = %v err=%v", got, err)
	}

	if _, _, _, err := tenancy.CreateTenant(db, newTenant("toko-satu")); !errors.Is(err, tenancy.ErrCodeTaken) {
		t.Fatalf("kode kembar: err = %v", err)
	}
	var n int64
	db.Model(&models.Tenant{}).Count(&n)
	if n != 1 {
		t.Fatalf("tenants = %d, want 1", n)
	}
}

func TestCreateTenant_ZeroLimitsMeanUnlimited(t *testing.T) {
	db := testutil.Open(t, true)
	in := newTenant("tanpa-batas")
	in.MaxStores, in.MaxUsers = 0, 0
	tn, _, _, err := tenancy.CreateTenant(db, in)
	if err != nil {
		t.Fatal(err)
	}
	var got models.Tenant
	db.First(&got, tn.ID)
	if got.MaxStores != 0 || got.MaxUsers != 0 {
		t.Fatalf("0 harus tersimpan sebagai 0 (tanpa batas), bukan default kolom: %+v", got)
	}
}

func TestStoresForAndStoreUserIDs(t *testing.T) {
	db := testutil.Open(t, true)
	tnA, s1, ownerA, _ := tenancy.CreateTenant(db, newTenant("usaha-a"))
	_, sB, ownerB, _ := tenancy.CreateTenant(db, newTenant("usaha-b"))
	s2 := models.Store{TenantID: tnA.ID, Name: "Cabang", Active: true}
	s3 := models.Store{TenantID: tnA.ID, Name: "Tutup", Active: true}
	db.Create(&s2)
	db.Create(&s3)
	db.Model(&s3).Update("active", false)

	kasir := models.User{TenantID: tnA.ID, Username: "kasir", Name: "K", Role: models.RoleCashier, PasswordHash: "x", Active: true}
	db.Create(&kasir)
	db.Create(&models.UserStore{UserID: kasir.ID, StoreID: s2.ID})

	ids := func(ss []models.Store) []uint {
		out := []uint{}
		for _, s := range ss {
			out = append(out, s.ID)
		}
		return out
	}
	ownerStores, _ := tenancy.StoresFor(db, ownerA)
	if !slices.Equal(ids(ownerStores), []uint{s1.ID, s2.ID}) {
		t.Fatalf("owner A: %v (toko nonaktif dan toko tenant lain tidak boleh ikut)", ids(ownerStores))
	}
	kasirStores, _ := tenancy.StoresFor(db, &kasir)
	if !slices.Equal(ids(kasirStores), []uint{s2.ID}) {
		t.Fatalf("kasir: %v", ids(kasirStores))
	}

	atS1, _ := tenancy.StoreUserIDs(db, s1.ID)
	atS2, _ := tenancy.StoreUserIDs(db, s2.ID)
	atSB, _ := tenancy.StoreUserIDs(db, sB.ID)
	if !slices.Equal(atS1, []string{ownerA.ID}) {
		t.Fatalf("toko 1: %v (kasir hanya di toko 2)", atS1)
	}
	if len(atS2) != 2 || !slices.Contains(atS2, ownerA.ID) || !slices.Contains(atS2, kasir.ID) {
		t.Fatalf("toko 2: %v", atS2)
	}
	if !slices.Equal(atSB, []string{ownerB.ID}) {
		t.Fatalf("toko tenant B: %v", atSB)
	}
}
