package eventbus

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"

	"gorm.io/gorm"

	"github.com/adcwb/payment-gateway/internal/data/model"
)

// WebhookSink delivers each event as an HMAC-SHA256-signed HTTP POST to every
// enabled endpoint the target merchant has configured
// (docs/design/05-webhooks-and-eventbus.md). A merchant with zero configured
// endpoints trivially "succeeds" every delivery (nothing to send).
type WebhookSink struct {
	db     *gorm.DB
	client *http.Client
}

func NewWebhookSink(db *gorm.DB) *WebhookSink {
	return &WebhookSink{db: db, client: &http.Client{Timeout: 5 * time.Second}}
}

func (s *WebhookSink) Name() string { return "webhook" }

func (s *WebhookSink) Deliver(ctx context.Context, eventType, merchantID string, payload []byte) error {
	var endpoints []model.PayMerchantWebhookEndpoint
	if err := s.db.WithContext(ctx).Where("merchant_id = ? AND enabled = ?", merchantID, true).Find(&endpoints).Error; err != nil {
		return err
	}
	for _, ep := range endpoints {
		if err := s.post(ctx, ep, eventType, payload); err != nil {
			return fmt.Errorf("webhook endpoint %s: %w", ep.ID, err)
		}
	}
	return nil
}

func (s *WebhookSink) post(ctx context.Context, ep model.PayMerchantWebhookEndpoint, eventType string, payload []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ep.URL, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Payment-Gateway-Event", eventType)
	req.Header.Set("X-Payment-Gateway-Signature", sign(ep.Secret, payload))
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("endpoint returned status %d", resp.StatusCode)
	}
	return nil
}

func sign(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}
