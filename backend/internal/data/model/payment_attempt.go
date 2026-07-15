package model

import "time"

// Attempt outcomes — one per PayPaymentAttempt row. The skipped_* values
// exist so a candidate the confirm loop never actually called still leaves a
// record of *why* (docs/superpowers/specs/2026-07-15-payment-channel-refactor-design.md
// Part I §3) — without them "no eligible channel could authorize this
// payment" is undiagnosable after the fact.
const (
	AttemptOutcomeAuthorized        = "authorized"
	AttemptOutcomeCaptured          = "captured"
	AttemptOutcomePending           = "pending"
	AttemptOutcomeDeclined          = "declined"
	AttemptOutcomeTransportError    = "transport_error"
	AttemptOutcomeSkippedBreaker    = "skipped_breaker"
	AttemptOutcomeSkippedDisabled   = "skipped_disabled"
	AttemptOutcomeSkippedCapability = "skipped_capability"
	AttemptOutcomeSkippedConfig     = "skipped_config"
)

// PayPaymentAttempt is a first-class record of one channel candidate
// considered for one PaymentIntent confirm — the bridge between PaymentIntent
// and Routing: the only place a routing decision and its outcome are visible
// together. One row per candidate per confirm, including skips.
type PayPaymentAttempt struct {
	ID              uint      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	CreatedAt       time.Time `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	PaymentIntentID string    `gorm:"column:payment_intent_id;type:varchar(40);not null;index" json:"paymentIntentId"`
	MerchantID      string    `gorm:"column:merchant_id;type:varchar(40);index" json:"merchantId"`
	ChannelID       string    `gorm:"column:channel_id;type:varchar(40);index" json:"channelId"`
	RoutingRuleID   string    `gorm:"column:routing_rule_id;type:varchar(40)" json:"routingRuleId"`
	Seq             int       `gorm:"column:seq" json:"seq"`
	Outcome         string    `gorm:"column:outcome;type:varchar(32);not null" json:"outcome"`
	FailureReason   string    `gorm:"column:failure_reason;type:varchar(256)" json:"failureReason"`
	LatencyMs       int64     `gorm:"column:latency_ms" json:"latencyMs"`
}

func (PayPaymentAttempt) TableName() string { return "pay_payment_attempts" }
