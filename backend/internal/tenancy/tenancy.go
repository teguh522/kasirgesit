// Package tenancy berisi aturan tenant/toko yang dipakai handler, middleware, dan tes:
// membuat tenant, membaca fitur aktif, dan menentukan toko yang boleh diakses pengguna.
package tenancy

import (
	"errors"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"kasirgesit/internal/features"
	"kasirgesit/internal/models"
)

var (
	ErrCodeTaken = errors.New("kode usaha sudah dipakai")
	codeRe       = regexp.MustCompile(`^[a-z0-9-]{3,30}$`)
)

// ValidationError = isian tidak sah; pesannya berbahasa Indonesia dan aman ditampilkan.
type ValidationError string

func (e ValidationError) Error() string { return string(e) }

type NewTenant struct {
	Code          string
	Name          string
	BusinessType  string
	StoreName     string // bawaan: Name
	OwnerUsername string
	OwnerName     string
	OwnerPassword string
	MaxStores     int // 0 = tanpa batas
	MaxUsers      int // 0 = tanpa batas
}

// CreateTenant membuat tenant, toko pertama, owner, dan fitur dari preset jenis usaha dalam satu transaksi.
func CreateTenant(db *gorm.DB, in NewTenant) (*models.Tenant, *models.Store, *models.User, error) {
	in.Code = strings.ToLower(strings.TrimSpace(in.Code))
	in.Name = strings.TrimSpace(in.Name)
	in.StoreName = strings.TrimSpace(in.StoreName)
	in.OwnerUsername = strings.ToLower(strings.TrimSpace(in.OwnerUsername))
	in.OwnerName = strings.TrimSpace(in.OwnerName)
	if in.StoreName == "" {
		in.StoreName = in.Name
	}
	switch {
	case !codeRe.MatchString(in.Code):
		return nil, nil, nil, ValidationError("Kode usaha harus 3 sampai 30 karakter: huruf kecil, angka, atau tanda hubung.")
	case in.Name == "":
		return nil, nil, nil, ValidationError("Nama usaha wajib diisi.")
	case !features.Selectable(in.BusinessType):
		return nil, nil, nil, ValidationError("Jenis usaha ini belum tersedia. Pilih retail.")
	case in.OwnerUsername == "" || in.OwnerName == "":
		return nil, nil, nil, ValidationError("Nama pengguna dan nama lengkap owner wajib diisi.")
	case len(in.OwnerPassword) < 8:
		return nil, nil, nil, ValidationError("Kata sandi owner minimal 8 karakter.")
	case in.MaxStores < 0 || in.MaxUsers < 0:
		return nil, nil, nil, ValidationError("Batas toko dan pengguna tidak boleh minus.")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.OwnerPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, nil, nil, err
	}

	tenant := &models.Tenant{
		Code: in.Code, Name: in.Name, BusinessType: in.BusinessType, Status: models.TenantActive,
		MaxStores: in.MaxStores, MaxUsers: in.MaxUsers,
	}
	var store *models.Store
	var owner *models.User
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(tenant).Error; err != nil {
			return err
		}
		if err := SetLimits(tx, tenant, in.MaxStores, in.MaxUsers); err != nil {
			return err
		}
		store = &models.Store{TenantID: tenant.ID, Name: in.StoreName, Active: true}
		if err := tx.Create(store).Error; err != nil {
			return err
		}
		owner = &models.User{
			TenantID: tenant.ID, Username: in.OwnerUsername, Name: in.OwnerName,
			Role: models.RoleOwner, PasswordHash: string(hash), Active: true,
		}
		if err := tx.Create(owner).Error; err != nil {
			return err
		}
		return SetFeatures(tx, tenant.ID, features.Preset(in.BusinessType))
	})
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return nil, nil, nil, ErrCodeTaken
	}
	if err != nil {
		return nil, nil, nil, err
	}
	return tenant, store, owner, nil
}

// SetLimits menyimpan batas toko dan pengguna (0 = tanpa batas). Perlu dipisah dari Create karena GORM
// mengganti nilai 0 dengan default kolom (1 dan 5) saat insert.
func SetLimits(db *gorm.DB, t *models.Tenant, maxStores, maxUsers int) error {
	t.MaxStores, t.MaxUsers = maxStores, maxUsers
	return db.Model(t).Select("max_stores", "max_users").Updates(map[string]any{"max_stores": maxStores, "max_users": maxUsers}).Error
}

// SetFeatures mengganti daftar modul aktif tenant (kunci tak sah atau inti diabaikan).
func SetFeatures(db *gorm.DB, tenantID uint, keys []string) error {
	if err := db.Where("tenant_id = ?", tenantID).Delete(&models.TenantFeature{}).Error; err != nil {
		return err
	}
	for _, k := range features.Modules(keys) {
		if err := db.Create(&models.TenantFeature{TenantID: tenantID, FeatureKey: k}).Error; err != nil {
			return err
		}
	}
	return nil
}

// Features mengembalikan modul aktif tenant, terurut menurut katalog (selalu larik, bukan nil).
func Features(db *gorm.DB, tenantID uint) ([]string, error) {
	var keys []string
	if err := db.Model(&models.TenantFeature{}).Where("tenant_id = ?", tenantID).Pluck("feature_key", &keys).Error; err != nil {
		return nil, err
	}
	return features.Modules(keys), nil
}

// StoresFor mengembalikan toko aktif yang boleh diakses pengguna, urut id.
// Owner: semua toko aktif tenantnya. Admin/kasir: toko di user_stores.
func StoresFor(db *gorm.DB, u *models.User) ([]models.Store, error) {
	stores := []models.Store{}
	q := db.Where("tenant_id = ? AND active = ?", u.TenantID, true)
	if u.Role != models.RoleOwner {
		q = q.Where("id IN (?)", db.Model(&models.UserStore{}).Select("store_id").Where("user_id = ?", u.ID))
	}
	if err := q.Order("id ASC").Find(&stores).Error; err != nil {
		return nil, err
	}
	return stores, nil
}

// StoreUserIDs mengembalikan id semua pengguna (aktif maupun tidak) yang punya akses ke toko:
// owner tenant toko itu, dan admin/kasir yang tercatat di user_stores.
func StoreUserIDs(db *gorm.DB, storeID uint) ([]string, error) {
	var ids []string
	err := db.Raw(`SELECT u.id FROM users u JOIN stores s ON s.id = ? AND s.tenant_id = u.tenant_id
		WHERE u.role = ? OR EXISTS (SELECT 1 FROM user_stores us WHERE us.user_id = u.id AND us.store_id = s.id)`,
		storeID, models.RoleOwner).Scan(&ids).Error
	return ids, err
}

// Snapshot = hasil pemeriksaan tenant+toko yang dipakai TenantGuard.
type Snapshot struct {
	TenantID uint
	StoreID  uint
	Status   string // status tenant; kosong bila tenant tidak ada
	SubEnd   string // tanggal berakhir langganan (tahap 24); kosong = tanpa batas
	StoreOK  bool   // toko ada, aktif, dan milik tenant
	Features map[string]bool
	LoadedAt time.Time
}

// Load membaca keadaan tenant dan toko saat ini.
func Load(db *gorm.DB, tenantID, storeID uint) (*Snapshot, error) {
	snap := &Snapshot{TenantID: tenantID, StoreID: storeID, Features: map[string]bool{}, LoadedAt: time.Now()}
	var t models.Tenant
	if err := db.Select("id", "status", "subscription_end").Where("id = ?", tenantID).Limit(1).Find(&t).Error; err != nil {
		return nil, err
	}
	if t.ID == 0 {
		return snap, nil
	}
	snap.Status = t.Status
	snap.SubEnd = t.SubscriptionEnd
	var n int64
	if err := db.Model(&models.Store{}).Where("id = ? AND tenant_id = ? AND active = ?", storeID, tenantID, true).Count(&n).Error; err != nil {
		return nil, err
	}
	snap.StoreOK = n > 0
	keys, err := Features(db, tenantID)
	if err != nil {
		return nil, err
	}
	for _, k := range keys {
		snap.Features[k] = true
	}
	return snap, nil
}
