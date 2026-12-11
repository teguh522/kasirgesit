package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"kasirgesit/internal/audit"
	"kasirgesit/internal/httpx"
	"kasirgesit/internal/models"
)

// Stores mengelola daftar toko milik tenant (owner).
type Stores struct {
	DB *gorm.DB
}

type storesInput struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Footer  string `json:"footer"`
	Active  *bool  `json:"active"`
}

const msgStoreLimit = "Batas jumlah toko paket Anda tercapai. Hubungi Kasirgesit untuk menambah."

func (in *storesInput) validate() string {
	in.Name = strings.TrimSpace(in.Name)
	in.Address = strings.TrimSpace(in.Address)
	in.Footer = strings.TrimSpace(in.Footer)
	switch {
	case in.Name == "":
		return "Nama toko wajib diisi."
	case utf8.RuneCountInString(in.Name) > 100:
		return "Nama toko maksimal 100 karakter. Persingkat namanya."
	case utf8.RuneCountInString(in.Address) > 255, utf8.RuneCountInString(in.Footer) > 255:
		return "Alamat dan catatan kaki maksimal 255 karakter. Persingkat teksnya."
	}
	return ""
}

// lockTenant mengunci baris tenant dalam transaksi agar pemeriksaan batas tidak balapan.
func lockTenant(tx *gorm.DB, id uint) (*models.Tenant, error) {
	var t models.Tenant
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&t, id).Error
	return &t, err
}

// List: semua toko tenant, termasuk yang nonaktif.
func (s *Stores) List(w http.ResponseWriter, r *http.Request) {
	stores := []models.Store{}
	if err := s.DB.Where("tenant_id = ?", tenantID(r)).Order("id ASC").Find(&stores).Error; err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal memuat toko. Coba lagi.")
		return
	}
	httpx.JSON(w, http.StatusOK, stores)
}

func (s *Stores) Create(w http.ResponseWriter, r *http.Request) {
	var in storesInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.validate(); msg != "" {
		httpx.Error(w, http.StatusUnprocessableEntity, msg)
		return
	}
	store := models.Store{TenantID: tenantID(r), Name: in.Name, Address: in.Address, Footer: in.Footer, Active: true}
	limited := false
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		t, err := lockTenant(tx, store.TenantID)
		if err != nil {
			return err
		}
		var n int64
		if err := tx.Model(&models.Store{}).Where("tenant_id = ? AND active = ?", t.ID, true).Count(&n).Error; err != nil {
			return err
		}
		if t.MaxStores > 0 && int(n) >= t.MaxStores {
			limited = true
			return nil
		}
		return tx.Create(&store).Error
	})
	switch {
	case err != nil:
		saveFailed(w, err)
	case limited:
		httpx.Error(w, http.StatusConflict, msgStoreLimit)
	default:
		audit.Record(s.DB, r, audit.Entry{Action: audit.BranchCreate, EntityType: "store", EntityID: strconv.FormatUint(uint64(store.ID), 10),
			Summary: fmt.Sprintf("Menambah toko %s.", store.Name)})
		httpx.JSON(w, http.StatusCreated, store)
	}
}

func (s *Stores) Update(w http.ResponseWriter, r *http.Request) {
	var in storesInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.validate(); msg != "" {
		httpx.Error(w, http.StatusUnprocessableEntity, msg)
		return
	}
	var store, before models.Store
	conflict := ""
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		t, err := lockTenant(tx, tenantID(r))
		if err != nil {
			return err
		}
		if err := tx.Where("id = ? AND tenant_id = ?", r.PathValue("id"), t.ID).First(&store).Error; err != nil {
			return err
		}
		before = store
		if in.Active != nil && *in.Active != store.Active {
			var n int64
			if err := tx.Model(&models.Store{}).Where("tenant_id = ? AND active = ? AND id <> ?", t.ID, true, store.ID).Count(&n).Error; err != nil {
				return err
			}
			switch {
			case !*in.Active && n == 0:
				conflict = "Harus ada minimal satu toko aktif. Tambah atau aktifkan toko lain dulu."
				return nil
			case *in.Active && t.MaxStores > 0 && int(n)+1 > t.MaxStores:
				conflict = msgStoreLimit
				return nil
			}
			store.Active = *in.Active
		}
		store.Name, store.Address, store.Footer = in.Name, in.Address, in.Footer
		return tx.Save(&store).Error
	})
	switch {
	case conflict != "":
		httpx.Error(w, http.StatusConflict, conflict)
	case err != nil:
		notFoundOrFail(w, err)
	default:
		active := func(v bool) string {
			if v {
				return "aktif"
			}
			return "nonaktif"
		}
		if diff := audit.Join(
			audit.Change("nama", before.Name, store.Name),
			audit.Change("alamat", orDash(before.Address), orDash(store.Address)),
			audit.Change("catatan kaki", orDash(before.Footer), orDash(store.Footer)),
			audit.Change("status", active(before.Active), active(store.Active)),
		); diff != "" {
			audit.Record(s.DB, r, audit.Entry{Action: audit.BranchUpdate, EntityType: "store", EntityID: strconv.FormatUint(uint64(store.ID), 10),
				Summary: fmt.Sprintf("Mengubah toko %s: %s.", before.Name, diff)})
		}
		httpx.JSON(w, http.StatusOK, store)
	}
}
