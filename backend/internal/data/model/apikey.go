package model

import (
	"time"

	"gorm.io/gorm"
)

// PayAPIKey authenticates merchant-facing PaymentService calls — mirrors
// ai-gateway's AIVirtualKey (sk-vk-*). Only the SHA-256 hash of the secret is
// stored; the plaintext secret is shown to the caller exactly once, at creation.
type PayAPIKey struct {
	ID        string         `gorm:"column:id;primaryKey;type:varchar(40)" json:"id"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`

	MerchantID string     `gorm:"column:merchant_id;type:varchar(40);not null;index" json:"merchantId"`
	Name       string     `gorm:"type:varchar(128);not null" json:"name"`
	Prefix     string     `gorm:"type:varchar(24);not null" json:"prefix"`
	SecretHash string     `gorm:"column:secret_hash;type:varchar(64);not null;uniqueIndex" json:"-"`
	// No `default:true` tag — see channel.go's comment on the GORM
	// zero-value/Create-time-default interaction; MerchantUseCase.CreateAPIKey
	// sets this explicitly.
	Enabled    bool       `json:"enabled"`
	LastUsedAt *time.Time `gorm:"column:last_used_at" json:"lastUsedAt"`
}

func (PayAPIKey) TableName() string { return "pay_api_keys" }

// PayAdminUser is a human operator of the merchant console — mirrors
// ai-gateway's AIUser. RBAC role is per-merchant (MerchantRoles), plus a
// platform-wide admin flag for global objects (channels shared across
// merchants, admin key management).
type PayAdminUser struct {
	ID        string         `gorm:"column:id;primaryKey;type:varchar(40)" json:"id"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`

	Email            string `gorm:"type:varchar(256);not null;uniqueIndex" json:"email"`
	DisplayName      string `gorm:"column:display_name;type:varchar(128)" json:"displayName"`
	IsPlatformAdmin  bool   `gorm:"column:is_platform_admin;default:false" json:"isPlatformAdmin"`
}

func (PayAdminUser) TableName() string { return "pay_admin_users" }

// PayAdminUserMerchantRole assigns one ranked role to a user within one merchant.
type PayAdminUserMerchantRole struct {
	ID         uint   `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID     string `gorm:"column:user_id;type:varchar(40);not null;uniqueIndex:uk_user_merchant" json:"userId"`
	MerchantID string `gorm:"column:merchant_id;type:varchar(40);not null;uniqueIndex:uk_user_merchant" json:"merchantId"`
	Role       string `gorm:"type:varchar(16);not null" json:"role"`
}

func (PayAdminUserMerchantRole) TableName() string { return "pay_admin_user_merchant_roles" }

// PayAdminKey is a bearer credential for the management API (pk-adm-*),
// mirroring ai-gateway's admin API key (aik-*).
type PayAdminKey struct {
	ID        string         `gorm:"column:id;primaryKey;type:varchar(40)" json:"id"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`

	Name            string `gorm:"type:varchar(128);not null" json:"name"`
	Prefix          string `gorm:"type:varchar(24);not null" json:"prefix"`
	SecretHash      string `gorm:"column:secret_hash;type:varchar(64);not null;uniqueIndex" json:"-"`
	IsPlatformAdmin bool   `gorm:"column:is_platform_admin;default:false" json:"isPlatformAdmin"`
	// No `default:true` tag — see channel.go's comment; AuthUseCase.CreateAdminKey sets this explicitly.
	Enabled bool `json:"enabled"`
}

func (PayAdminKey) TableName() string { return "pay_admin_keys" }
