package biz

import (
	"context"
	"net/http"

	"github.com/go-kratos/kratos/v2/log"
)

// WebhookUseCase is the thin inbound-webhook layer: verify the channel's
// signature, parse its channel-specific payload into a normalized
// channel.WebhookEvent, then hand off to PaymentUseCase.ApplyWebhookEvent.
// Kept separate from PaymentUseCase because it's an HTTP-adjacent concern
// (reads *http.Request) that has no business being on the lifecycle type
// itself (docs/design/05-webhooks-and-eventbus.md).
type WebhookUseCase struct {
	channels *ChannelUseCase
	payments *PaymentUseCase
	logger   *log.Helper
}

func NewWebhookUseCase(channels *ChannelUseCase, payments *PaymentUseCase, logger log.Logger) *WebhookUseCase {
	return &WebhookUseCase{channels: channels, payments: payments, logger: log.NewHelper(logger)}
}

// HandleWebhook processes one inbound webhook delivery for channelID.
func (uc *WebhookUseCase) HandleWebhook(ctx context.Context, channelID string, r *http.Request, body []byte) error {
	ch, err := uc.channels.GetChannel(ctx, channelID)
	if err != nil {
		return ErrWebhookChannelUnknown
	}
	adapter, ok := uc.channels.Adapter(ch)
	if !ok {
		return ErrChannelKindUnknown
	}
	cfg, err := uc.channels.DecryptedConfig(ch)
	if err != nil {
		return err
	}
	if err := adapter.VerifyWebhook(cfg, r, body); err != nil {
		uc.logger.Warnf("webhook: signature verification failed channel=%s err=%v", channelID, err)
		return ErrWebhookSignatureInvalid
	}
	evt, err := adapter.ParseWebhookEvent(body)
	if err != nil {
		return err
	}
	if evt == nil {
		return nil // unhandled event type for this channel — not an error
	}
	return uc.payments.ApplyWebhookEvent(ctx, evt)
}
