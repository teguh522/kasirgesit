package handlers

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	log "github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"kasirgesit/internal/audit"
	"kasirgesit/internal/httpx"
	"kasirgesit/internal/models"
)

type User struct {
	DB *gorm.DB
	// OnRevoke dipanggil setelah versi sesi pengguna naik (mengosongkan cache TenantGuard).
	OnRevoke func()
}

type userInput struct {
	Username string `json:"username"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Password string `json:"password"` // kosong saat edit = tidak diubah
	Active   *bool  `json:"active"`
	StoreIDs []uint `json:"store_ids"` // toko yang boleh diakses admin/kasir; nil saat edit = tidak diubah
}

// userOut = pengguna + toko yang boleh diakses (kosong untuk owner: otomatis semua toko).
type userOut struct {
	models.User
	StoreIDs []uint `json:"store_ids"`
}

const msgUserLimit = "Batas jumlah pengguna paket Anda tercapai. Hubungi Kasirgesit untuk menambah."

// checkStores memastikan semua toko ada dan milik tenant; mengembalikan daftar tanpa duplikat.
func checkStores(tx *gorm.DB, tenant uint, ids []uint) ([]uint, bool, error) {
	seen := map[uint]bool{}
	uniq := []uint{}
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			uniq = append(uniq, id)
		}
	}
	if len(uniq) == 0 {
		return nil, false, nil
	}
	var n int64
	err := tx.Model(&models.Store{}).Where("tenant_id = ? AND id IN ?", tenant, uniq).Count(&n).Error
	return uniq, int(n) == len(uniq), err
}

func (u *User) storeIDsOf(ids []string) (map[string][]uint, error) {
	out := map[string][]uint{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []models.UserStore
	if err := u.DB.Where("user_id IN ?", ids).Order("store_id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.UserID] = append(out[r.UserID], r.StoreID)
	}
	return out, nil
}

func (u *User) List(w http.ResponseWriter, r *http.Request) {
	users := []models.User{}
	if err := u.DB.Where("tenant_id = ?", tenantID(r)).Order("name ASC").Find(&users).Error; err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal memuat pengguna. Coba lagi.")
		return
	}
	ids := make([]string, len(users))
	for i, x := range users {
		ids[i] = x.ID
	}
	access, err := u.storeIDsOf(ids)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal memuat pengguna. Coba lagi.")
		return
	}
	out := make([]userOut, len(users))
	for i, x := range users {
		out[i] = userOut{User: x, StoreIDs: append([]uint{}, access[x.ID]...)}
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (u *User) Create(w http.ResponseWriter, r *http.Request) {
	var in userInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := validateUser(&in, true); msg != "" {
		httpx.Error(w, http.StatusUnprocessableEntity, msg)
		return
	}
	if in.Role == models.RoleOwner {
		httpx.Error(w, http.StatusUnprocessableEntity, "Peran owner tidak bisa diberikan di sini. Pilih admin atau kasir.")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal menyimpan. Coba lagi.")
		return
	}
	user := models.User{
		TenantID: tenantID(r), Username: in.Username, Name: in.Name, Role: in.Role,
		PasswordHash: string(hash), Active: true,
	}
	msg := ""
	var stores []uint
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		t, err := lockTenant(tx, user.TenantID)
		if err != nil {
			return err
		}
		var ok bool
		if stores, ok, err = checkStores(tx, t.ID, in.StoreIDs); err != nil {
			return err
		} else if !ok {
			msg = "Pilih minimal satu toko milik usaha Anda untuk pengguna ini."
			return nil
		}
		if t.MaxUsers > 0 {
			var n int64
			if err := tx.Model(&models.User{}).Where("tenant_id = ? AND active = ?", t.ID, true).Count(&n).Error; err != nil {
				return err
			}
			if int(n) >= t.MaxUsers {
				msg = msgUserLimit
				return nil
			}
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		for _, sid := range stores {
			if err := tx.Create(&models.UserStore{UserID: user.ID, StoreID: sid}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	switch {
	case err != nil:
		saveFailed(w, err)
	case msg == msgUserLimit:
		httpx.Error(w, http.StatusConflict, msg)
	case msg != "":
		httpx.Error(w, http.StatusUnprocessableEntity, msg)
	default:
		audit.Record(u.DB, r, audit.Entry{Action: audit.UserCreate, EntityType: "user", EntityID: user.ID,
			Summary: fmt.Sprintf("Menambah pengguna %s (%s), peran %s, %d toko.", user.Name, user.Username, user.Role, len(stores))})
		httpx.JSON(w, http.StatusCreated, userOut{User: user, StoreIDs: stores})
	}
}

func (u *User) Update(w http.ResponseWriter, r *http.Request) {
	var in userInput
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := validateUser(&in, false); msg != "" {
		httpx.Error(w, http.StatusUnprocessableEntity, msg)
		return
	}
	var user models.User
	if err := u.DB.Where("id = ? AND tenant_id = ?", r.PathValue("id"), tenantID(r)).First(&user).Error; err != nil {
		notFoundOrFail(w, err)
		return
	}
	// Peran owner tidak diubah lewat endpoint ini; owner terakhir tidak boleh dinonaktifkan.
	if user.Role == models.RoleOwner {
		if in.Role != models.RoleOwner {
			httpx.Error(w, http.StatusConflict, "Peran owner tidak bisa diubah di sini. Hubungi Kasirgesit.")
			return
		}
		if in.Active != nil && !*in.Active {
			var n int64
			u.DB.Model(&models.User{}).Where("tenant_id = ? AND role = ? AND active = ? AND id <> ?",
				user.TenantID, models.RoleOwner, true, user.ID).Count(&n)
			if n == 0 {
				httpx.Error(w, http.StatusConflict, "Harus ada minimal satu owner aktif. Tambah owner lain dulu.")
				return
			}
		}
	} else if in.Role == models.RoleOwner {
		httpx.Error(w, http.StatusUnprocessableEntity, "Peran owner tidak bisa diberikan di sini. Pilih admin atau kasir.")
		return
	}
	before := user
	user.Username, user.Name, user.Role = in.Username, in.Name, in.Role
	reactivating := false
	if in.Active != nil {
		reactivating = *in.Active && !user.Active
		user.Active = *in.Active
	}
	if in.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "Gagal menyimpan. Coba lagi.")
			return
		}
		user.PasswordHash = string(hash)
	}
	msg := ""
	var stores []uint
	err := u.DB.Transaction(func(tx *gorm.DB) error {
		t, err := lockTenant(tx, user.TenantID)
		if err != nil {
			return err
		}
		if reactivating && t.MaxUsers > 0 {
			var n int64
			if err := tx.Model(&models.User{}).Where("tenant_id = ? AND active = ? AND id <> ?", t.ID, true, user.ID).Count(&n).Error; err != nil {
				return err
			}
			if int(n)+1 > t.MaxUsers {
				msg = msgUserLimit
				return nil
			}
		}
		if user.Role == models.RoleOwner {
			// Owner otomatis memegang semua toko; kiriman store_ids diabaikan.
			if err := tx.Where("user_id = ?", user.ID).Delete(&models.UserStore{}).Error; err != nil {
				return err
			}
		} else if in.StoreIDs != nil {
			var ok bool
			if stores, ok, err = checkStores(tx, t.ID, in.StoreIDs); err != nil {
				return err
			} else if !ok {
				msg = "Pilih minimal satu toko milik usaha Anda untuk pengguna ini."
				return nil
			}
			if err := tx.Where("user_id = ?", user.ID).Delete(&models.UserStore{}).Error; err != nil {
				return err
			}
			for _, sid := range stores {
				if err := tx.Create(&models.UserStore{UserID: user.ID, StoreID: sid}).Error; err != nil {
					return err
				}
			}
		}
		return tx.Save(&user).Error
	})
	switch {
	case err != nil:
		saveFailed(w, err)
		return
	case msg == msgUserLimit:
		httpx.Error(w, http.StatusConflict, msg)
		return
	case msg != "":
		httpx.Error(w, http.StatusUnprocessableEntity, msg)
		return
	}
	reset := ""
	if in.Password != "" {
		reset = "sandi direset"
	}
	// Sandi, peran, status, atau akses toko berubah: semua token pengguna itu dicabut (tahap 16).
	storesChanged := in.StoreIDs != nil && user.Role != models.RoleOwner
	if in.Password != "" || before.Role != user.Role || before.Active != user.Active || storesChanged {
		if _, err := revokeSessions(u.DB, user.ID, u.OnRevoke); err != nil {
			log.Errorf("cabut sesi %s: %v", user.ID, err)
		}
	}
	storesNote := ""
	if in.StoreIDs != nil && user.Role != models.RoleOwner {
		storesNote = fmt.Sprintf("akses toko diatur ulang (%d toko)", len(stores))
	}
	active := func(v bool) string {
		if v {
			return "aktif"
		}
		return "nonaktif"
	}
	if diff := audit.Join(
		audit.Change("nama", before.Name, user.Name),
		audit.Change("username", before.Username, user.Username),
		audit.Change("peran", before.Role, user.Role),
		audit.Change("status", active(before.Active), active(user.Active)),
		reset, storesNote,
	); diff != "" {
		audit.Record(u.DB, r, audit.Entry{Action: audit.UserUpdate, EntityType: "user", EntityID: user.ID,
			Summary: fmt.Sprintf("Mengubah pengguna %s: %s.", before.Name, diff)})
	}
	access, err := u.storeIDsOf([]string{user.ID})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal memuat pengguna. Coba lagi.")
		return
	}
	httpx.JSON(w, http.StatusOK, userOut{User: user, StoreIDs: append([]uint{}, access[user.ID]...)})
}

func validateUser(in *userInput, creating bool) string {
	in.Username = strings.ToLower(strings.TrimSpace(in.Username))
	in.Name = strings.TrimSpace(in.Name)
	switch {
	case in.Username == "":
		return "Nama pengguna wajib diisi."
	case in.Name == "":
		return "Nama lengkap wajib diisi."
	case !slices.Contains([]string{models.RoleOwner, models.RoleAdmin, models.RoleCashier}, in.Role):
		return "Peran harus admin atau kasir."
	case creating && in.Password == "":
		return "Kata sandi atau PIN wajib diisi."
	case in.Password != "" && in.Role != models.RoleCashier && len(in.Password) < 8:
		return "Kata sandi admin minimal 8 karakter."
	case in.Password != "" && len(in.Password) < 4:
		return "PIN kasir minimal 4 karakter."
	}
	return ""
}
