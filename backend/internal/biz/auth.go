package biz

import (
	"context"
	"crypto/subtle"

	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/gorm"

	"github.com/adcwb/payment-gateway/internal/data/model"
)

// Role is a fixed, ranked RBAC role — mirrors ai-gateway's four-role matrix
// (docs/design/03-multi-tenancy-and-auth.md).
type Role string

const (
	RoleViewer Role = "viewer"
	RoleMember Role = "member"
	RoleAdmin  Role = "admin"
	RoleOwner  Role = "owner"
)

func roleRank(r Role) int {
	switch r {
	case RoleOwner:
		return 4
	case RoleAdmin:
		return 3
	case RoleMember:
		return 2
	case RoleViewer:
		return 1
	default:
		return 0
	}
}

// Principal is the resolved identity of a management-plane caller — the
// bootstrap admin token, an admin API key, or (future) an OIDC session all
// collapse to this one shape, mirroring ai-gateway's biz.Principal.
type Principal struct {
	Subject         string
	DisplayName     string
	IsPlatformAdmin bool
	MerchantRoles   map[string]Role
}

// BootstrapPrincipal is the synthetic platform-admin identity granted to the
// bootstrap admin token — always available, never stored in the DB.
func BootstrapPrincipal() Principal {
	return Principal{Subject: "bootstrap", DisplayName: "bootstrap admin", IsPlatformAdmin: true, MerchantRoles: map[string]Role{}}
}

// RoleFor returns the caller's effective role for a merchant-scoped object.
// A platform admin is always treated as Owner everywhere.
func (p Principal) RoleFor(merchantID string) Role {
	if p.IsPlatformAdmin {
		return RoleOwner
	}
	if r, ok := p.MerchantRoles[merchantID]; ok {
		return r
	}
	return ""
}

// HasRole reports whether the caller's role for merchantID is at least min.
func (p Principal) HasRole(merchantID string, min Role) bool {
	return roleRank(p.RoleFor(merchantID)) >= roleRank(min)
}

// AuthUseCase resolves principals and manages admin users/keys — mirrors
// ai-gateway's auth.go (D04). OIDC/SSO session login is designed
// (docs/design/03) but not implemented in this initial version; only the
// bootstrap admin token and admin API key principal kinds resolve here.
type AuthUseCase struct {
	db     *gorm.DB
	logger *log.Helper
}

func NewAuthUseCase(db *gorm.DB, logger log.Logger) *AuthUseCase {
	return &AuthUseCase{db: db, logger: log.NewHelper(logger)}
}

// ResolveBootstrap checks a bearer token against the configured bootstrap
// admin token using a constant-time comparison (mirrors ai-gateway's
// admin_auth.go) — a plain `!=` would let a timing attack narrow down the
// token byte-by-byte from response latency.
func (uc *AuthUseCase) ResolveBootstrap(token, configured string) (Principal, bool) {
	if configured == "" || token == "" || subtle.ConstantTimeCompare([]byte(token), []byte(configured)) != 1 {
		return Principal{}, false
	}
	return BootstrapPrincipal(), true
}

// ResolveAdminKey authenticates an admin API key (pk-adm-*) bearer token.
func (uc *AuthUseCase) ResolveAdminKey(ctx context.Context, secret string) (Principal, error) {
	hash := hashSecret(secret)
	var key model.PayAdminKey
	if err := uc.db.WithContext(ctx).Where("secret_hash = ? AND enabled = ?", hash, true).First(&key).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return Principal{}, ErrUnauthorized
		}
		return Principal{}, err
	}
	return Principal{
		Subject:         "adminkey:" + key.ID,
		DisplayName:     key.Name,
		IsPlatformAdmin: key.IsPlatformAdmin,
		MerchantRoles:   map[string]Role{},
	}, nil
}

func (uc *AuthUseCase) CreateAdminUser(ctx context.Context, email, displayName string, isPlatformAdmin bool, merchantRoles map[string]Role) (*model.PayAdminUser, error) {
	if email == "" {
		return nil, ErrUserNotFound
	}
	u := &model.PayAdminUser{ID: newID("usr"), Email: email, DisplayName: displayName, IsPlatformAdmin: isPlatformAdmin}
	if err := uc.db.WithContext(ctx).Create(u).Error; err != nil {
		return nil, err
	}
	for merchantID, role := range merchantRoles {
		if !validRole(role) {
			return nil, ErrRoleInvalid
		}
		if err := uc.db.WithContext(ctx).Create(&model.PayAdminUserMerchantRole{
			UserID: u.ID, MerchantID: merchantID, Role: string(role),
		}).Error; err != nil {
			return nil, err
		}
	}
	return u, nil
}

func (uc *AuthUseCase) ListAdminUsers(ctx context.Context) ([]model.PayAdminUser, error) {
	var items []model.PayAdminUser
	if err := uc.db.WithContext(ctx).Order("created_at desc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (uc *AuthUseCase) MerchantRolesForUser(ctx context.Context, userID string) (map[string]Role, error) {
	var rows []model.PayAdminUserMerchantRole
	if err := uc.db.WithContext(ctx).Where("user_id = ?", userID).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[string]Role, len(rows))
	for _, r := range rows {
		out[r.MerchantID] = Role(r.Role)
	}
	return out, nil
}

func (uc *AuthUseCase) CreateAdminKey(ctx context.Context, name string, isPlatformAdmin bool) (*model.PayAdminKey, string, error) {
	if name == "" {
		return nil, "", ErrAPIKeyInvalid
	}
	plaintext, prefix, hash := newSecret("pk-adm")
	key := &model.PayAdminKey{
		ID:              newID("adk"),
		Name:            name,
		Prefix:          prefix,
		SecretHash:      hash,
		IsPlatformAdmin: isPlatformAdmin,
		Enabled:         true,
	}
	if err := uc.db.WithContext(ctx).Create(key).Error; err != nil {
		return nil, "", err
	}
	return key, plaintext, nil
}

func (uc *AuthUseCase) ListAdminKeys(ctx context.Context) ([]model.PayAdminKey, error) {
	var items []model.PayAdminKey
	if err := uc.db.WithContext(ctx).Order("created_at desc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func validRole(r Role) bool {
	switch r {
	case RoleViewer, RoleMember, RoleAdmin, RoleOwner:
		return true
	default:
		return false
	}
}

// WriteAudit appends one row to pay_admin_audit_logs — call from every
// state-changing management RPC (docs/design/03).
func (uc *AuthUseCase) WriteAudit(ctx context.Context, principal, action, entityType, entityID string, metadata []byte) {
	entry := &model.PayAdminAuditLog{Principal: principal, Action: action, EntityType: entityType, EntityID: entityID}
	if len(metadata) > 0 {
		entry.Metadata = metadata
	}
	if err := uc.db.WithContext(ctx).Create(entry).Error; err != nil {
		uc.logger.Warnf("auth: audit log write failed action=%s entity=%s/%s err=%v", action, entityType, entityID, err)
	}
}
