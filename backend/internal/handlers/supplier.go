package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"kasirgesit/internal/httpx"
	"kasirgesit/internal/models"
)

// Kontrak lengkap: backend/doc/api.md (bagian Supplier dan PO, tahap 8).

const (
	maxSupplierName    = 100
	maxSupplierPhone   = 30
	maxSupplierAddress = 255
	maxSupplierList    = 1000
)

type Suppliers struct {
	DB *gorm.DB
}

type supplierInput struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Address string `json:"address"`
	Note    string `json:"note"`
	Active  *bool  `json:"active"`
}

func (in *supplierInput) clean() string {
	in.Name, in.Phone = strings.TrimSpace(in.Name), strings.TrimSpace(in.Phone)
	in.Address, in.Note = strings.TrimSpace(in.Address), strings.TrimSpace(in.Note)
	switch {
	case in.Name == "":
		return "Nama supplier wajib diisi."
	case len([]rune(in.Name)) > maxSupplierName:
		return fmt.Sprintf("Nama supplier maksimal %d karakter.", maxSupplierName)
	case len([]rune(in.Phone)) > maxSupplierPhone:
		return fmt.Sprintf("Telepon maksimal %d karakter.", maxSupplierPhone)
	case len([]rune(in.Address)) > maxSupplierAddress:
		return fmt.Sprintf("Alamat maksimal %d karakter.", maxSupplierAddress)
	case len([]rune(in.Note)) > maxNoteLen:
		return fmt.Sprintf("Catatan maksimal %d karakter.", maxNoteLen)
	}
	return ""
}

func (in *supplierInput) active() bool { return in.Active == nil || *in.Active }

// nameTaken: nama sudah dipakai supplier lain (belum dihapus) di toko ini, tak peka huruf besar.
func (s *Suppliers) nameTaken(store uint, name, exceptID string) (bool, error) {
	var n int64
	q := s.DB.Model(&models.Supplier{}).Where("store_id = ? AND LOWER(name) = LOWER(?)", store, name)
	if exceptID != "" {
		q = q.Where("id <> ?", exceptID)
	}
	err := q.Count(&n).Error
	return n > 0, err
}

func (s *Suppliers) List(w http.ResponseWriter, r *http.Request) {
	q := s.DB.Where("store_id = ?", storeID(r))
	if t := strings.TrimSpace(r.URL.Query().Get("q")); t != "" {
		q = q.Where("LOWER(name) LIKE ? ESCAPE '\\'", "%"+escapeLike(strings.ToLower(t))+"%")
	}
	switch r.URL.Query().Get("active") {
	case "true":
		q = q.Where("active = true")
	case "false":
		q = q.Where("active = false")
	}
	out := []models.Supplier{}
	if err := q.Order("LOWER(name), id").Limit(maxSupplierList).Find(&out).Error; err != nil {
		log.Errorf("suppliers: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (s *Suppliers) Create(w http.ResponseWriter, r *http.Request) {
	var in supplierInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.clean(); msg != "" {
		httpx.Error(w, http.StatusUnprocessableEntity, msg)
		return
	}
	store := storeID(r)
	if taken, err := s.nameTaken(store, in.Name, ""); err != nil {
		notFoundOrFail(w, err)
		return
	} else if taken {
		httpx.Error(w, http.StatusConflict, "Supplier dengan nama itu sudah ada. Gunakan nama lain atau ubah supplier yang sudah ada.")
		return
	}
	sup := models.Supplier{StoreID: store, Name: in.Name, Phone: in.Phone, Address: in.Address, Note: in.Note, Active: in.active()}
	if err := s.DB.Create(&sup).Error; err != nil {
		log.Errorf("suppliers: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Gagal menyimpan supplier. Coba lagi.")
		return
	}
	httpx.JSON(w, http.StatusCreated, sup)
}

func validUUID(s string) bool { _, err := uuid.Parse(s); return err == nil }

func (s *Suppliers) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var in supplierInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.clean(); msg != "" {
		httpx.Error(w, http.StatusUnprocessableEntity, msg)
		return
	}
	if !validUUID(id) {
		httpx.Error(w, http.StatusNotFound, "Supplier tidak ditemukan. Muat ulang halaman lalu coba lagi.")
		return
	}
	store := storeID(r)
	var sup models.Supplier
	if err := s.DB.Where("id = ? AND store_id = ?", id, store).First(&sup).Error; err != nil {
		supplierNotFound(w, err)
		return
	}
	if taken, err := s.nameTaken(store, in.Name, id); err != nil {
		notFoundOrFail(w, err)
		return
	} else if taken {
		httpx.Error(w, http.StatusConflict, "Supplier dengan nama itu sudah ada. Gunakan nama lain atau ubah supplier yang sudah ada.")
		return
	}
	sup.Name, sup.Phone, sup.Address, sup.Note, sup.Active = in.Name, in.Phone, in.Address, in.Note, in.active()
	if err := s.DB.Save(&sup).Error; err != nil {
		log.Errorf("suppliers: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Gagal menyimpan supplier. Coba lagi.")
		return
	}
	httpx.JSON(w, http.StatusOK, sup)
}

func (s *Suppliers) Delete(w http.ResponseWriter, r *http.Request) {
	id, store := r.PathValue("id"), storeID(r)
	if !validUUID(id) {
		httpx.Error(w, http.StatusNotFound, "Supplier tidak ditemukan. Muat ulang halaman lalu coba lagi.")
		return
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var sup models.Supplier
		if err := tx.Where("id = ? AND store_id = ?", id, store).First(&sup).Error; err != nil {
			return err
		}
		var open int64
		if err := tx.Model(&models.PurchaseOrder{}).
			Where("store_id = ? AND supplier_id = ? AND status IN ?", store, id,
				[]string{models.POStatusDraft, models.POStatusOrdered, models.POStatusPartial}).Count(&open).Error; err != nil {
			return err
		}
		if open > 0 {
			return errSupplierHasOpenPO
		}
		return tx.Delete(&sup).Error
	})
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, errSupplierHasOpenPO):
		httpx.Error(w, http.StatusConflict, "Selesaikan atau batalkan PO supplier ini lebih dulu.")
	default:
		supplierNotFound(w, err)
	}
}

var errSupplierHasOpenPO = errors.New("supplier masih punya PO terbuka")

func supplierNotFound(w http.ResponseWriter, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		httpx.Error(w, http.StatusNotFound, "Supplier tidak ditemukan. Muat ulang halaman lalu coba lagi.")
		return
	}
	log.Errorf("suppliers: %v", err)
	httpx.Error(w, http.StatusInternalServerError, "Terjadi gangguan di server. Coba lagi sebentar.")
}
