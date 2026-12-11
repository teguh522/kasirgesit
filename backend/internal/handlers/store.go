package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"

	"kasirgesit/internal/audit"
	"kasirgesit/internal/httpx"
	"kasirgesit/internal/models"
)

type Store struct {
	DB *gorm.DB
}

type storeInput struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Footer  string `json:"footer"`
}

// Get mengembalikan profil toko (nama, alamat, catatan kaki struk).
func (s *Store) Get(w http.ResponseWriter, r *http.Request) {
	var store models.Store
	if err := s.DB.Where("id = ? AND tenant_id = ?", storeID(r), tenantID(r)).First(&store).Error; err != nil {
		notFoundOrFail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, store)
}

// Update mengganti seluruh profil toko (admin).
func (s *Store) Update(w http.ResponseWriter, r *http.Request) {
	var in storeInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	in.Address = strings.TrimSpace(in.Address)
	in.Footer = strings.TrimSpace(in.Footer)
	switch {
	case in.Name == "":
		httpx.Error(w, http.StatusUnprocessableEntity, "Nama toko wajib diisi.")
		return
	case utf8.RuneCountInString(in.Name) > 100:
		httpx.Error(w, http.StatusUnprocessableEntity, "Nama toko maksimal 100 karakter. Persingkat namanya.")
		return
	case utf8.RuneCountInString(in.Address) > 255, utf8.RuneCountInString(in.Footer) > 255:
		httpx.Error(w, http.StatusUnprocessableEntity, "Alamat dan catatan kaki maksimal 255 karakter. Persingkat teksnya.")
		return
	}

	var store models.Store
	if err := s.DB.Where("id = ? AND tenant_id = ?", storeID(r), tenantID(r)).First(&store).Error; err != nil {
		notFoundOrFail(w, err)
		return
	}
	before := store
	store.Name, store.Address, store.Footer = in.Name, in.Address, in.Footer
	if err := s.DB.Save(&store).Error; err != nil {
		saveFailed(w, err)
		return
	}
	if diff := audit.Join(
		audit.Change("nama", before.Name, store.Name),
		audit.Change("alamat", orDash(before.Address), orDash(store.Address)),
		audit.Change("catatan kaki", orDash(before.Footer), orDash(store.Footer)),
	); diff != "" {
		audit.Record(s.DB, r, audit.Entry{Action: audit.StoreUpdate, EntityType: "store", EntityID: strconv.FormatUint(uint64(store.ID), 10),
			Summary: fmt.Sprintf("Mengubah profil toko %s: %s.", before.Name, diff)})
	}
	httpx.JSON(w, http.StatusOK, store)
}
