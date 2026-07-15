package service

import (
	"io"
	"os"

	khttp "github.com/go-kratos/kratos/v2/transport/http"

	"github.com/adcwb/payment-gateway/internal/biz"
)

// WebhookHandler is a plain Kratos HTTP handler (not proto-generated — inbound
// PSP webhook payloads are channel-specific, not our own API surface) for
// POST /webhooks/{channelId}.
func WebhookHandler(webhooks *biz.WebhookUseCase) khttp.HandlerFunc {
	return func(ctx khttp.Context) error {
		channelID := ctx.Vars().Get("channelId")
		body, err := io.ReadAll(ctx.Request().Body)
		if err != nil {
			return ctx.String(400, "invalid body")
		}
		if err := webhooks.HandleWebhook(ctx, channelID, ctx.Request(), body); err != nil {
			return ctx.String(400, err.Error())
		}
		return ctx.String(200, "ok")
	}
}

// AppleDomainAssociationHandler serves the static Apple Pay domain
// verification file at GET /.well-known/apple-developer-merchantid-domain-association
// (docs/design/06-wallet-tokens-apple-google-pay.md) — Apple downloads this
// once to prove domain ownership before Apple Pay JS will work on it. The
// file's content is issued by Apple per registered domain/merchant; operators
// configure its path via PAYGW_APPLE_PAY_DOMAIN_ASSOCIATION_FILE.
func AppleDomainAssociationHandler(filePath string) khttp.HandlerFunc {
	return func(ctx khttp.Context) error {
		if filePath == "" {
			return ctx.String(404, "apple pay domain association file not configured")
		}
		data, err := os.ReadFile(filePath)
		if err != nil {
			return ctx.String(404, "not found")
		}
		return ctx.Blob(200, "text/plain", data)
	}
}
