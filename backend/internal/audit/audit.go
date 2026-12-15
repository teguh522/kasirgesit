// Package audit mencatat tindakan sensitif ke activity_logs. Pelaku, peran, tenant, dan toko selalu
// diambil dari token pada konteks permintaan, bukan dari input klien. Lihat doc/security.md.
package audit

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"kasirgesit/internal/middleware"
	"kasirgesit/internal/models"
)

// Kunci tindakan (lihat tabel di doc/api.md).
const (
	PasswordChange       = "auth.password_change"
	PasswordReset        = "auth.password_reset"
	SubscriptionUpdate   = "subscription.update"
	LogoutAll            = "auth.logout_all"
	Login                = "auth.login"
	LoginLocked          = "auth.login_locked"
	ReceiptReprint       = "receipt.reprint"
	ActivityExport       = "activity.export"
	UserCreate           = "user.create"
	UserUpdate           = "user.update"
	StoreUpdate          = "store.update"
	BranchCreate         = "branch.create"
	BranchUpdate         = "branch.update"
	ProductCreate        = "product.create"
	ProductUpdate        = "product.update"
	ProductDelete        = "product.delete"
	ProductImport        = "product.import"
	ProductRestock       = "product.restock"
	POOrder              = "po.order"
	POReceive            = "po.receive"
	POClose              = "po.close"
	POCancel             = "po.cancel"
	OpnameComplete       = "opname.complete"
	OpnameCancel         = "opname.cancel"
	ReturnCreate         = "return.create"
	SalePriceBelow       = "sale.price_below"
	SupplierReturnCreate = "supplier_return.create"
	WriteoffReport       = "writeoff.report"
	WriteoffApprove      = "writeoff.approve"
	WriteoffReject       = "writeoff.reject"
)

// Labels dipakai klien dan tes; urutan tidak penting.
var Actions = []string{
	PasswordChange, PasswordReset, SubscriptionUpdate, LogoutAll, Login, LoginLocked, ReceiptReprint, ActivityExport, UserCreate, UserUpdate, StoreUpdate, BranchCreate, BranchUpdate,
	ProductCreate, ProductUpdate, ProductDelete, ProductImport, ProductRestock,
	POOrder, POReceive, POClose, POCancel, OpnameComplete, OpnameCancel, ReturnCreate, SalePriceBelow, SupplierReturnCreate, WriteoffReport, WriteoffApprove, WriteoffReject,
}

type Entry struct {
	Action     string
	EntityType string
	EntityID   string
	Summary    string
}

// Record menulis satu catatan. Best-effort: galat hanya masuk log server dan tidak menggagalkan tindakan.
func Record(db *gorm.DB, r *http.Request, e Entry) {
	c, ok := middleware.FromContext(r.Context())
	if !ok {
		return
	}
	storeID := c.StoreID
	if tenantLevel(e.Action) {
		storeID = 0 // tindakan tingkat usaha tidak milik satu toko
	}
	row := models.ActivityLog{
		TenantID: c.TenantID, StoreID: storeID, UserID: c.Subject, Role: c.Role,
		Action: e.Action, EntityType: e.EntityType, EntityID: e.EntityID, Summary: e.Summary,
	}
	if err := db.Create(&row).Error; err != nil {
		log.Errorf("log aktivitas gagal ditulis (%s): %v", e.Action, err)
	}
}

// Actor adalah pelaku eksplisit untuk peristiwa tanpa token di konteks (login) atau yang dilaporkan perangkat.
type Actor struct {
	TenantID uint
	StoreID  uint
	UserID   string
	Role     string
}

// RecordAs seperti Record tetapi dengan pelaku eksplisit. clientID (boleh nil) membuat pencatatan idempoten:
// mengembalikan false bila id itu sudah pernah dicatat.
func RecordAs(db *gorm.DB, a Actor, e Entry, clientID *string) (bool, error) {
	if tenantLevel(e.Action) {
		a.StoreID = 0
	}
	row := models.ActivityLog{
		TenantID: a.TenantID, StoreID: a.StoreID, UserID: a.UserID, Role: a.Role,
		Action: e.Action, EntityType: e.EntityType, EntityID: e.EntityID, Summary: e.Summary, ClientID: clientID,
	}
	res := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&row)
	if res.Error != nil {
		log.Errorf("log aktivitas gagal ditulis (%s): %v", e.Action, res.Error)
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

// tenantLevel: pengguna, toko (cabang), dan sandi berlaku untuk seluruh usaha, bukan toko aktif di token.
func tenantLevel(action string) bool {
	return strings.HasPrefix(action, "user.") || strings.HasPrefix(action, "branch.") || strings.HasPrefix(action, "auth.") || strings.HasPrefix(action, "activity.")
}

// Rp memformat rupiah bulat seperti di antarmuka: "Rp 18.000" (minus: "-Rp 500").
func Rp(n int64) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.FormatInt(n, 10)
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	out := "Rp " + strings.Join(parts, ".")
	if neg {
		return "-" + out
	}
	return out
}

// Change menyusun "label A menjadi B" untuk satu field; kosong bila tidak berubah.
func Change(label, from, to string) string {
	if from == to {
		return ""
	}
	return fmt.Sprintf("%s %s menjadi %s", label, from, to)
}

// Join menggabungkan perubahan yang tidak kosong dengan "; ". Kosong bila tidak ada yang berubah.
func Join(parts ...string) string {
	var keep []string
	for _, p := range parts {
		if p != "" {
			keep = append(keep, p)
		}
	}
	return strings.Join(keep, "; ")
}
