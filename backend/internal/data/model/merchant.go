package model

import (
	"time"

	"gorm.io/gorm"
)

// PayMerchant is the top-level tenant — mirrors ai-gateway's Tenant.
type PayMerchant struct {
	ID        string         `gorm:"column:id;primaryKey;type:varchar(40)" json:"id"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`

	Name            string `gorm:"type:varchar(128);not null" json:"name"`
	DefaultCountry  string `gorm:"column:default_country;type:varchar(4);not null" json:"defaultCountry"`
	DefaultCurrency string `gorm:"column:default_currency;type:varchar(8);not null" json:"defaultCurrency"`
	// No `default:true` tag — see channel.go's comment; MerchantUseCase.CreateMerchant sets this explicitly.
	Enabled bool `json:"enabled"`
}

func (PayMerchant) TableName() string { return "pay_merchants" }

// PayStore is a sub-entity of a merchant (a storefront/channel of sale). Its
// country, if set, overrides the merchant default for cross-border/region
// determination — a merchant may sell through stores registered in different
// countries.
type PayStore struct {
	ID        string         `gorm:"column:id;primaryKey;type:varchar(40)" json:"id"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`

	MerchantID string `gorm:"column:merchant_id;type:varchar(40);not null;index" json:"merchantId"`
	Name       string `gorm:"type:varchar(128);not null" json:"name"`
	Country    string `gorm:"type:varchar(4)" json:"country"`
}

func (PayStore) TableName() string { return "pay_stores" }
