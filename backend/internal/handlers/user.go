package handlers

import (
	"net/http"
	"slices"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"kasirgesit/internal/httpx"
	"kasirgesit/internal/models"
)

type User struct {
	DB *gorm.DB
}

type userInput struct {
	Username string `json:"username"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Password string `json:"password"` // kosong saat edit = tidak diubah
	Active   *bool  `json:"active"`
}

func (u *User) List(w http.ResponseWriter, r *http.Request) {
	users := []models.User{}
	if err := u.DB.Where("store_id = ?", storeID(r)).Order("name ASC").Find(&users).Error; err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal memuat pengguna. Coba lagi.")
		return
	}
	httpx.JSON(w, http.StatusOK, users)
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
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Gagal menyimpan. Coba lagi.")
		return
	}
	user := models.User{
		StoreID: storeID(r), Username: in.Username, Name: in.Name, Role: in.Role,
		PasswordHash: string(hash), Active: true,
	}
	if err := u.DB.Create(&user).Error; err != nil {
		saveFailed(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, user)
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
	if err := u.DB.Where("id = ? AND store_id = ?", r.PathValue("id"), storeID(r)).First(&user).Error; err != nil {
		notFoundOrFail(w, err)
		return
	}
	// Jangan sampai toko tanpa admin aktif.
	if user.Role == models.RoleAdmin && (in.Role != models.RoleAdmin || (in.Active != nil && !*in.Active)) {
		var n int64
		u.DB.Model(&models.User{}).Where("store_id = ? AND role = ? AND active = ? AND id <> ?",
			user.StoreID, models.RoleAdmin, true, user.ID).Count(&n)
		if n == 0 {
			httpx.Error(w, http.StatusConflict, "Harus ada minimal satu admin aktif. Tambah admin lain dulu.")
			return
		}
	}
	user.Username, user.Name, user.Role = in.Username, in.Name, in.Role
	if in.Active != nil {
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
	if err := u.DB.Save(&user).Error; err != nil {
		saveFailed(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, user)
}

func validateUser(in *userInput, creating bool) string {
	in.Username = strings.ToLower(strings.TrimSpace(in.Username))
	in.Name = strings.TrimSpace(in.Name)
	switch {
	case in.Username == "":
		return "Nama pengguna wajib diisi."
	case in.Name == "":
		return "Nama lengkap wajib diisi."
	case !slices.Contains([]string{models.RoleAdmin, models.RoleCashier}, in.Role):
		return "Peran harus admin atau kasir."
	case creating && in.Password == "":
		return "Kata sandi atau PIN wajib diisi."
	case in.Password != "" && in.Role == models.RoleAdmin && len(in.Password) < 8:
		return "Kata sandi admin minimal 8 karakter."
	case in.Password != "" && len(in.Password) < 4:
		return "PIN kasir minimal 4 karakter."
	}
	return ""
}
