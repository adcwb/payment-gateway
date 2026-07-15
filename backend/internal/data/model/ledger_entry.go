package model

import "time"

const (
	LedgerEntryTypeAuthorize = "authorize"
	LedgerEntryTypeCapture   = "capture"
	LedgerEntryTypeSettle    = "settle"
	LedgerEntryTypeRefund    = "refund"
)

// PayLedgerEntry is one append-only accounting row per lifecycle transition —
// mirrors the idempotent ledger entries ai-gateway's BillingManager writes for
// freeze/settle. Never mutated or deleted; a refund is a new entry, not an
// edit of the original. When a transaction is cross-border, both the original
// (customer-facing) amount and the channel-reported settlement amount are
// recorded on the same row rather than forcing a single-currency conversion.
type PayLedgerEntry struct {
	ID        uint      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"createdAt"`

	MerchantID      string `gorm:"column:merchant_id;type:varchar(40);not null;index" json:"merchantId"`
	PaymentIntentID string `gorm:"column:payment_intent_id;type:varchar(40);not null;index" json:"paymentIntentId"`
	RefundID        string `gorm:"column:refund_id;type:varchar(40);index" json:"refundId"`

	EntryType string `gorm:"column:entry_type;type:varchar(16);not null" json:"entryType"`

	AmountMinor int64  `gorm:"column:amount_minor;not null" json:"amountMinor"`
	Currency    string `gorm:"type:varchar(8);not null" json:"currency"`

	SettlementAmountMinor int64  `gorm:"column:settlement_amount_minor" json:"settlementAmountMinor"`
	SettlementCurrency    string `gorm:"column:settlement_currency;type:varchar(8)" json:"settlementCurrency"`

	// IdempotencyKey guards against double-booking the same transition twice
	// (e.g. a retried webhook) — unique per (payment_intent_id, entry_type)
	// except refund, which is unique per refund id instead.
	IdempotencyKey string `gorm:"column:idempotency_key;type:varchar(160);uniqueIndex" json:"idempotencyKey"`
}

func (PayLedgerEntry) TableName() string { return "pay_ledger_entries" }
