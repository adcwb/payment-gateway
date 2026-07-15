package model

import (
	"time"

	"gorm.io/datatypes"
)

// Outbound event types emitted to merchant-configured webhook endpoints.
// One event type per PayPaymentIntent status a merchant would plausibly want
// to react to differently — a merchant reconciling their own order state
// needs to tell "customer confirmed, funds authorized but not yet captured"
// apart from "funds actually captured, ship the order" apart from "awaiting
// an async redirect/3DS/chain confirmation."
const (
	EventTypePaymentAuthorized = "payment.authorized"
	EventTypePaymentCaptured   = "payment.captured"
	EventTypePaymentPending    = "payment.pending"
	EventTypePaymentFailed     = "payment.failed"
	EventTypeRefundSucceeded   = "refund.succeeded"
	EventTypeRefundFailed      = "refund.failed"
)

// PayEventLog is the durable outbound-event log — mirrors ai-gateway's
// internal/biz/eventbus durable table. Bus.Publish appends a row; a sink
// poller reads rows after its own cursor position and delivers them.
type PayEventLog struct {
	ID        uint           `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	EventType string         `gorm:"column:event_type;type:varchar(64);not null" json:"eventType"`
	MerchantID string        `gorm:"column:merchant_id;type:varchar(40);not null;index" json:"merchantId"`
	Payload   datatypes.JSON `gorm:"type:json" json:"payload"`
}

func (PayEventLog) TableName() string { return "pay_event_log" }

// PayEventCursor tracks, per sink, the last PayEventLog.ID successfully delivered.
type PayEventCursor struct {
	SinkName string `gorm:"column:sink_name;primaryKey;type:varchar(64)" json:"sinkName"`
	CursorID uint   `gorm:"column:cursor_id;default:0" json:"cursorId"`
}

func (PayEventCursor) TableName() string { return "pay_event_cursors" }

// PayMerchantWebhookEndpoint is a merchant-configured HTTP endpoint that
// receives the outbound events above, HMAC-signed.
type PayMerchantWebhookEndpoint struct {
	ID         string    `gorm:"column:id;primaryKey;type:varchar(40)" json:"id"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	MerchantID string    `gorm:"column:merchant_id;type:varchar(40);not null;index" json:"merchantId"`
	URL        string    `gorm:"type:varchar(512);not null" json:"url"`
	Secret     string    `gorm:"type:varchar(128);not null" json:"-"`
	// No `default:true` tag — see channel.go's comment. There is no CRUD
	// biz method for this model yet (P1 follow-up); whichever one is added
	// must set Enabled explicitly on create, the same way CreateChannel does.
	Enabled bool `json:"enabled"`
}

func (PayMerchantWebhookEndpoint) TableName() string { return "pay_merchant_webhook_endpoints" }
