package model

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const (
	CrossBorderScopeAny          = "any"
	CrossBorderScopeDomesticOnly = "domestic_only"
	CrossBorderScopeCrossBorder  = "cross_border_only"
)

// PayRoutingRule maps (region, method_type, cross-border scope) to an ordered
// chain of channel IDs — mirrors ai-gateway's AIModelMapping.fallback_chain,
// resolved by the same router/breaker candidate-selection logic.
type PayRoutingRule struct {
	ID        string         `gorm:"column:id;primaryKey;type:varchar(40)" json:"id"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`

	// MerchantID empty = global default rule, used when a merchant has no
	// rule of its own for a given (region, method_type, cross_border_scope).
	MerchantID       string         `gorm:"column:merchant_id;type:varchar(40);index" json:"merchantId"`
	Region           string         `gorm:"type:varchar(8);not null" json:"region"` // ISO country code, or "*"
	MethodType       string         `gorm:"column:method_type;type:varchar(24);not null" json:"methodType"`
	CrossBorderScope string         `gorm:"column:cross_border_scope;type:varchar(24);not null;default:any" json:"crossBorderScope"`
	ChannelChain     datatypes.JSON `gorm:"column:channel_chain;type:json" json:"channelChain"` // ordered []string of channel IDs
	Priority         int            `gorm:"default:0" json:"priority"`                          // lower = evaluated first
}

func (PayRoutingRule) TableName() string { return "pay_routing_rules" }
