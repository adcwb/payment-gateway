package model

import (
	"time"

	"gorm.io/gorm"
)

// MethodType string identifiers — mirror payment.v1.MethodType, kept as plain
// strings at the DB/biz boundary the same way ai-gateway keeps provider dialect
// as a string column rather than round-tripping through the proto enum.
const (
	MethodTypeCard      = "card"
	MethodTypeApplePay  = "apple_pay"
	MethodTypeGooglePay = "google_pay"
	MethodTypeAlipay    = "alipay"
	MethodTypeWeChatPay = "wechat_pay"
	MethodTypePayPal    = "paypal"
	MethodTypeCrypto    = "crypto"
)

const (
	CardNetworkVisa       = "visa"
	CardNetworkMastercard = "mastercard"
	CardNetworkAmex       = "amex"
	CardNetworkUnionPay   = "unionpay"
)

// Payment lifecycle state machine (docs/design/02-payment-lifecycle-and-ledger.md).
const (
	PaymentStatusCreated           = "created"
	PaymentStatusPending           = "pending"
	PaymentStatusAuthorized        = "authorized"
	PaymentStatusCaptured          = "captured"
	PaymentStatusSettled           = "settled"
	PaymentStatusFailed            = "failed"
	PaymentStatusCanceled          = "canceled"
	PaymentStatusExpired           = "expired"
	PaymentStatusRefundPending     = "refund_pending"
	PaymentStatusPartiallyRefunded = "partially_refunded"
	PaymentStatusRefunded          = "refunded"
)

// PayPaymentIntent is the central transaction record — one row per checkout
// attempt, moving through the state machine above. Mirrors the shape of
// ai-gateway's billing ledger subject (the thing being metered/settled),
// generalized to card/wallet/crypto payment collection instead of AI usage.
type PayPaymentIntent struct {
	ID        string         `gorm:"column:id;primaryKey;type:varchar(40)" json:"id"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`

	MerchantID string `gorm:"column:merchant_id;type:varchar(40);not null;index" json:"merchantId"`
	StoreID    string `gorm:"column:store_id;type:varchar(40);index" json:"storeId"`

	AmountMinor int64  `gorm:"column:amount_minor;not null" json:"amountMinor"`
	Currency    string `gorm:"type:varchar(8);not null" json:"currency"`

	CapturedAmountMinor int64  `gorm:"column:captured_amount_minor;default:0" json:"capturedAmountMinor"`
	CapturedCurrency    string `gorm:"column:captured_currency;type:varchar(8)" json:"capturedCurrency"`

	// SettlementAmountMinor/SettlementCurrency record what the channel actually
	// reports settling to the merchant. For a cross-border transaction this may
	// be a different currency and amount than AmountMinor/Currency — the
	// gateway never quotes its own FX rate, it only records the channel's
	// figure (docs/design/07-cross-border-payments-and-fx.md).
	SettlementAmountMinor int64  `gorm:"column:settlement_amount_minor" json:"settlementAmountMinor"`
	SettlementCurrency    string `gorm:"column:settlement_currency;type:varchar(8)" json:"settlementCurrency"`
	SettlementFxRate      string `gorm:"column:settlement_fx_rate;type:varchar(32)" json:"settlementFxRate"`

	MethodType string `gorm:"column:method_type;type:varchar(24);not null" json:"methodType"`
	CardNetwork string `gorm:"column:card_network;type:varchar(24)" json:"cardNetwork"`
	Status      string `gorm:"type:varchar(24);not null;index" json:"status"`

	Region              string `gorm:"type:varchar(8)" json:"region"`
	CardIssuingCountry  string `gorm:"column:card_issuing_country;type:varchar(8)" json:"cardIssuingCountry"`
	IsCrossBorder       bool   `gorm:"column:is_cross_border;default:false" json:"isCrossBorder"`

	ChannelID        string `gorm:"column:channel_id;type:varchar(40);index" json:"channelId"`
	ChannelReference string `gorm:"column:channel_reference;type:varchar(128)" json:"channelReference"`

	IdempotencyKey string `gorm:"column:idempotency_key;type:varchar(128);uniqueIndex" json:"idempotencyKey"`
	PurposeCode    string `gorm:"column:purpose_code;type:varchar(32)" json:"purposeCode"`
	ClientSecret   string `gorm:"column:client_secret;type:varchar(128)" json:"-"`
	FailureReason  string `gorm:"column:failure_reason;type:varchar(256)" json:"failureReason"`

	// PaymentMethodToken is the opaque channel-issued token confirming this
	// intent supplied (e.g. a Stripe PaymentMethod id). Never a raw PAN.
	PaymentMethodToken string `gorm:"column:payment_method_token;type:varchar(128)" json:"-"`
}

func (PayPaymentIntent) TableName() string { return "pay_payment_intents" }

const (
	RefundStatusPending   = "pending"
	RefundStatusSucceeded = "succeeded"
	RefundStatusFailed    = "failed"
)

// PayRefund is a (possibly partial) refund against a PayPaymentIntent.
type PayRefund struct {
	ID        string         `gorm:"column:id;primaryKey;type:varchar(40)" json:"id"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`

	PaymentIntentID string `gorm:"column:payment_intent_id;type:varchar(40);not null;index" json:"paymentIntentId"`
	AmountMinor     int64  `gorm:"column:amount_minor;not null" json:"amountMinor"`
	Currency        string `gorm:"type:varchar(8);not null" json:"currency"`
	Status          string `gorm:"type:varchar(24);not null" json:"status"`

	ChannelReference string `gorm:"column:channel_reference;type:varchar(128)" json:"channelReference"`
	Reason           string `gorm:"type:varchar(256)" json:"reason"`
	IdempotencyKey   string `gorm:"column:idempotency_key;type:varchar(128);uniqueIndex" json:"idempotencyKey"`
}

func (PayRefund) TableName() string { return "pay_refunds" }
