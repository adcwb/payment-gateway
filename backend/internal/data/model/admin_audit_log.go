package model

import (
	"time"

	"gorm.io/datatypes"
)

// PayAdminAuditLog records every state-changing management-plane call —
// mirrors ai-gateway's ai_admin_audit_logs. Compliance-critical for a payment
// system: who created/updated/deleted which channel, routing rule, merchant,
// API key, or admin user, and when.
type PayAdminAuditLog struct {
	ID         uint           `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	CreatedAt  time.Time      `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	Principal  string         `gorm:"type:varchar(128);not null" json:"principal"`
	Action     string         `gorm:"type:varchar(64);not null" json:"action"`
	EntityType string         `gorm:"column:entity_type;type:varchar(64);not null" json:"entityType"`
	EntityID   string         `gorm:"column:entity_id;type:varchar(64)" json:"entityId"`
	Metadata   datatypes.JSON `gorm:"type:json" json:"metadata"`
}

func (PayAdminAuditLog) TableName() string { return "pay_admin_audit_logs" }
