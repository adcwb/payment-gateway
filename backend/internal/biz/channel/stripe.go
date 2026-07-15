package channel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	stripesdk "github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/paymentintent"
	"github.com/stripe/stripe-go/v81/refund"
	"github.com/stripe/stripe-go/v81/webhook"
)

// asCardDeclineReason returns the decline message and true when err is a
// Stripe card_error — a business verdict the customer already received
// (insufficient funds, fraud block, expired card, ...), not a channel/
// transport failure. Callers must return this as a *Result{Status: Failed}
// rather than a Go error: an error here would make ConfirmPaymentIntent
// fail over to the next channel in the chain for the very same declined
// card (internal/biz/payment.go only fails over on a transport error), and
// would make the circuit breaker count a customer's bad card as a channel
// health signal — five declined cards in the configured window would trip
// the breaker on an otherwise perfectly healthy Stripe account.
func asCardDeclineReason(err error) (string, bool) {
	var serr *stripesdk.Error
	if errors.As(err, &serr) && serr.Type == stripesdk.ErrorTypeCard {
		return serr.Msg, true
	}
	return "", false
}

// StripeAdapter is the one fully-wired real channel in this initial version
// (docs/design/01-channel-adapters-and-routing.md P0 scope decision) — it
// covers card + Apple Pay + Google Pay, since all three arrive at Stripe as a
// tokenized "card" PaymentMethod (Apple Pay/Google Pay tokenization surfaces
// as `payment_method.card.wallet.type == "apple_pay"|"google_pay"` on
// Stripe's side, not a distinct payment_method_type) — this adapter never
// needs to branch on MethodType, it always speaks the PaymentIntents API.
//
// Required Config.Credentials keys: "secret_key" (sk_test_... / sk_live_...),
// optional "webhook_secret" (whsec_...) for VerifyWebhook.
type StripeAdapter struct{}

func NewStripeAdapter() *StripeAdapter { return &StripeAdapter{} }

func (StripeAdapter) Kind() string { return "stripe" }

func (StripeAdapter) Metadata() Metadata {
	return Metadata{
		DisplayName: "Stripe",
		IconKey:     "stripe",
		DocsURL:     "https://stripe.com/docs/api",
		CredentialFields: []CredentialField{
			{
				Key: "secret_key", Label: "Secret Key", Type: FieldTypePassword, Secret: true, Required: true,
				Pattern: `^(sk|rk)_(test|live)_`, Example: "sk_test_...",
			},
			{
				Key: "webhook_secret", Label: "Webhook Signing Secret", Type: FieldTypePassword, Secret: true,
				Pattern: `^whsec_`, Example: "whsec_...", Description: "Required only to verify inbound webhooks.",
			},
		},
		MaxCapabilities: Capabilities{
			SupportedMethods:    []MethodType{MethodCard, MethodApplePay, MethodGooglePay},
			SupportedRegions:    []string{"*"},
			SupportedCurrencies: []string{"*"},
			SupportsCrossBorder: true,
		},
	}
}

func (StripeAdapter) piClient(cfg Config) paymentintent.Client {
	return paymentintent.Client{B: stripesdk.GetBackend(stripesdk.APIBackend), Key: cfg.Credentials["secret_key"]}
}

func (StripeAdapter) refundClient(cfg Config) refund.Client {
	return refund.Client{B: stripesdk.GetBackend(stripesdk.APIBackend), Key: cfg.Credentials["secret_key"]}
}

func (a StripeAdapter) Authorize(ctx context.Context, cfg Config, req AuthorizeRequest) (*AuthorizeResult, error) {
	params := &stripesdk.PaymentIntentParams{
		Amount:             stripesdk.Int64(req.Amount.AmountMinor),
		Currency:           stripesdk.String(req.Amount.Currency),
		PaymentMethod:      stripesdk.String(req.PaymentMethodToken),
		PaymentMethodTypes: []*string{stripesdk.String("card")},
		CaptureMethod:      stripesdk.String("manual"),
		Confirm:            stripesdk.Bool(true),
		Metadata:           req.Metadata,
	}
	if req.ReturnURL != "" {
		params.ReturnURL = stripesdk.String(req.ReturnURL)
	}
	params.AddExpand("latest_charge")
	params.SetIdempotencyKey(req.IdempotencyKey)
	params.Context = ctx

	pi, err := a.piClient(cfg).New(params)
	if err != nil {
		if reason, ok := asCardDeclineReason(err); ok {
			return &AuthorizeResult{Status: StatusFailed, FailureReason: reason}, nil
		}
		return nil, fmt.Errorf("stripe: create payment intent: %w", err)
	}
	return stripePIToAuthorizeResult(pi), nil
}

func (a StripeAdapter) Capture(ctx context.Context, cfg Config, req CaptureRequest) (*CaptureResult, error) {
	params := &stripesdk.PaymentIntentCaptureParams{
		AmountToCapture: stripesdk.Int64(req.Amount.AmountMinor),
	}
	params.Context = ctx
	pi, err := a.piClient(cfg).Capture(req.ChannelReference, params)
	if err != nil {
		if reason, ok := asCardDeclineReason(err); ok {
			return &CaptureResult{Status: StatusFailed, FailureReason: reason}, nil
		}
		return nil, fmt.Errorf("stripe: capture payment intent: %w", err)
	}
	status := StatusFailed
	if pi.Status == stripesdk.PaymentIntentStatusSucceeded {
		status = StatusCaptured
	}
	return &CaptureResult{
		Status:           status,
		SettlementAmount: Money{Currency: string(pi.Currency), AmountMinor: pi.Amount},
	}, nil
}

func (a StripeAdapter) Void(ctx context.Context, cfg Config, req VoidRequest) (*VoidResult, error) {
	params := &stripesdk.PaymentIntentCancelParams{}
	if req.Reason != "" {
		params.CancellationReason = stripesdk.String(req.Reason)
	}
	params.Context = ctx
	pi, err := a.piClient(cfg).Cancel(req.ChannelReference, params)
	if err != nil {
		return nil, fmt.Errorf("stripe: cancel payment intent: %w", err)
	}
	status := StatusFailed
	if pi.Status == stripesdk.PaymentIntentStatusCanceled {
		status = StatusCanceled
	}
	return &VoidResult{Status: status}, nil
}

func (a StripeAdapter) Refund(ctx context.Context, cfg Config, req RefundRequest) (*RefundResult, error) {
	params := &stripesdk.RefundParams{
		PaymentIntent: stripesdk.String(req.ChannelReference),
		Amount:        stripesdk.Int64(req.Amount.AmountMinor),
	}
	if req.Reason != "" {
		params.Reason = stripesdk.String(req.Reason)
	}
	params.SetIdempotencyKey(req.IdempotencyKey)
	params.Context = ctx

	rf, err := a.refundClient(cfg).New(params)
	if err != nil {
		if reason, ok := asCardDeclineReason(err); ok {
			return &RefundResult{Status: StatusFailed, FailureReason: reason}, nil
		}
		return nil, fmt.Errorf("stripe: create refund: %w", err)
	}
	status := StatusFailed
	switch rf.Status {
	case stripesdk.RefundStatusSucceeded:
		status = StatusSucceeded
	case stripesdk.RefundStatusPending:
		status = StatusPending
	}
	return &RefundResult{ChannelReference: rf.ID, Status: status}, nil
}

func (a StripeAdapter) QueryStatus(ctx context.Context, cfg Config, channelReference string) (*StatusResult, error) {
	params := &stripesdk.PaymentIntentParams{}
	params.AddExpand("latest_charge")
	params.Context = ctx
	pi, err := a.piClient(cfg).Get(channelReference, params)
	if err != nil {
		return nil, fmt.Errorf("stripe: get payment intent: %w", err)
	}
	res := stripePIToAuthorizeResult(pi)
	return &StatusResult{Status: res.Status, FailureReason: res.FailureReason}, nil
}

func (StripeAdapter) VerifyWebhook(cfg Config, r *http.Request, body []byte) error {
	secret := cfg.Credentials["webhook_secret"]
	if secret == "" {
		return fmt.Errorf("stripe: no webhook_secret configured for this channel")
	}
	_, err := webhook.ConstructEvent(body, r.Header.Get("Stripe-Signature"), secret)
	return err
}

func (StripeAdapter) ParseWebhookEvent(body []byte) (*WebhookEvent, error) {
	var evt stripesdk.Event
	if err := json.Unmarshal(body, &evt); err != nil {
		return nil, fmt.Errorf("stripe: decode webhook event: %w", err)
	}
	switch evt.Type {
	case "payment_intent.succeeded", "payment_intent.amount_capturable_updated",
		"payment_intent.payment_failed", "payment_intent.canceled":
		var pi stripesdk.PaymentIntent
		if err := json.Unmarshal(evt.Data.Raw, &pi); err != nil {
			return nil, fmt.Errorf("stripe: decode payment intent from webhook: %w", err)
		}
		res := stripePIToAuthorizeResult(&pi)
		typ := "payment.authorized"
		switch res.Status {
		case StatusCaptured:
			typ = "payment.captured"
		case StatusFailed:
			typ = "payment.failed"
		}
		return &WebhookEvent{
			EventID:          evt.ID,
			OccurredAt:       time.Unix(evt.Created, 0),
			Type:             typ,
			ChannelReference: pi.ID,
			Status:           res.Status,
			FailureReason:    res.FailureReason,
		}, nil
	case "charge.refunded", "refund.updated":
		var rf stripesdk.Refund
		if err := json.Unmarshal(evt.Data.Raw, &rf); err != nil {
			return nil, fmt.Errorf("stripe: decode refund from webhook: %w", err)
		}
		typ := "refund.succeeded"
		status := StatusSucceeded
		if rf.Status != stripesdk.RefundStatusSucceeded {
			typ = "refund.failed"
			status = StatusFailed
		}
		var ref string
		if rf.PaymentIntent != nil {
			ref = rf.PaymentIntent.ID
		}
		return &WebhookEvent{EventID: evt.ID, OccurredAt: time.Unix(evt.Created, 0), Type: typ, ChannelReference: ref, Status: status}, nil
	default:
		return nil, nil // unhandled event type: not an error, just nothing to act on
	}
}

func stripePIToAuthorizeResult(pi *stripesdk.PaymentIntent) *AuthorizeResult {
	res := &AuthorizeResult{
		ChannelReference: pi.ID,
		ClientSecret:     pi.ClientSecret,
	}
	switch pi.Status {
	case stripesdk.PaymentIntentStatusRequiresCapture:
		res.Status = StatusAuthorized
	case stripesdk.PaymentIntentStatusSucceeded:
		res.Status = StatusCaptured
	case stripesdk.PaymentIntentStatusRequiresAction, stripesdk.PaymentIntentStatusProcessing,
		stripesdk.PaymentIntentStatusRequiresConfirmation:
		res.Status = StatusPending
	case stripesdk.PaymentIntentStatusCanceled:
		res.Status = StatusCanceled
	default:
		res.Status = StatusFailed
		res.FailureReason = string(pi.Status)
	}
	if pi.LatestCharge != nil && pi.LatestCharge.PaymentMethodDetails != nil && pi.LatestCharge.PaymentMethodDetails.Card != nil {
		card := pi.LatestCharge.PaymentMethodDetails.Card
		res.CardNetwork = string(card.Network)
		res.CardIssuingCountry = card.Country
	}
	if pi.LastPaymentError != nil {
		res.FailureReason = pi.LastPaymentError.Msg
	}
	return res
}
