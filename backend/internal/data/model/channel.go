package model

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Channel kind identifiers — dispatch key for internal/biz/channel's adapter registry.
const (
	ChannelKindStripe                = "stripe"
	ChannelKindAlipay                = "alipay"
	ChannelKindWeChatPay             = "wechat_pay"
	ChannelKindPayPal                = "paypal"
	ChannelKindUnionPay              = "unionpay"
	ChannelKindCrossBorderSpecialist = "cross_border_specialist"
	ChannelKindCryptoProcessor       = "crypto_processor"
)

// PayChannel is a configured Payment Channel — one PSP/acquirer/wallet/crypto
// processor account. Mirrors ai-gateway's AIProvider. Credentials are
// AES-256-GCM encrypted at rest (pkg.EncryptAES) and never serialized back out.
type PayChannel struct {
	ID        string         `gorm:"column:id;primaryKey;type:varchar(40)" json:"id"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`

	// MerchantID empty = platform-level channel available to every merchant
	// (the common case: one Stripe account behind the gateway serving many
	// merchants). Set it to scope a channel to a single merchant's own PSP account.
	MerchantID string `gorm:"column:merchant_id;type:varchar(40);index" json:"merchantId"`
	Name       string `gorm:"type:varchar(128);not null" json:"name"`
	Kind       string `gorm:"type:varchar(32);not null" json:"kind"`
	// No `default:true` GORM tag on these two: GORM omits a bool field from
	// the INSERT when its Go value is the zero value (false) and the column
	// has a `default:` tag, letting the DB's own default silently win — a
	// channel deliberately created with SandboxMode:false (going live) would
	// come back sandbox_mode=true. Explicit application-level defaults live
	// in ChannelUseCase.CreateChannel instead.
	Enabled     bool `json:"enabled"`
	SandboxMode bool `gorm:"column:sandbox_mode" json:"sandboxMode"`

	// Capability bits the routing engine filters candidates by.
	SupportedMethods        datatypes.JSON `gorm:"column:supported_methods;type:json" json:"supportedMethods"`
	SupportedRegions        datatypes.JSON `gorm:"column:supported_regions;type:json" json:"supportedRegions"`
	SupportedCurrencies     datatypes.JSON `gorm:"column:supported_currencies;type:json" json:"supportedCurrencies"`
	SupportsCrossBorder     bool           `gorm:"column:supports_cross_border;default:false" json:"supportsCrossBorder"`
	SupportedIssuingRegions datatypes.JSON `gorm:"column:supported_issuing_regions;type:json" json:"supportedIssuingRegions"`

	Weight int `gorm:"default:100" json:"weight"`

	// CredentialsEncrypted holds an AES-256-GCM-encrypted JSON blob of the
	// adapter-specific credential map (e.g. {"secret_key": "sk_test_..."}).
	// Never exposed via json — write-only from the API's perspective. Updated
	// via a per-key merge (ChannelUseCase.UpdateChannel), never a blind
	// replace — see mergeCredentials in channel_admin.go.
	CredentialsEncrypted string `gorm:"column:credentials_encrypted;type:text" json:"-"`
	// CredentialsUpdatedAt is set whenever CredentialsEncrypted changes —
	// the console's rotation-auditability signal (design doc Part II §13).
	// Nil until the first credential is ever set.
	CredentialsUpdatedAt *time.Time `gorm:"column:credentials_updated_at" json:"credentialsUpdatedAt"`
}

func (PayChannel) TableName() string { return "pay_channels" }
