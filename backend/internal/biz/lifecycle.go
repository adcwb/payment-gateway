package biz

import (
	"github.com/adcwb/payment-gateway/internal/biz/channel"
	"github.com/adcwb/payment-gateway/internal/data/model"
)

// paymentTransitions is the single authority on legal PaymentIntent status
// transitions (docs/superpowers/specs/2026-07-15-payment-channel-refactor-design.md
// Part I §2). Every status write in this package — Confirm, Capture, Cancel,
// Refund, and the inbound webhook path — goes through CanTransition instead
// of an inline per-path switch. Terminal states (failed, canceled, expired,
// refunded) have no outgoing edges. refund_pending is reserved for a future
// async-refund flow (refund state currently lives on PayRefund, not here)
// and gains edges when that flow is built.
var paymentTransitions = map[string][]string{
	model.PaymentStatusCreated: {
		model.PaymentStatusPending, model.PaymentStatusCanceled, model.PaymentStatusExpired,
	},
	model.PaymentStatusPending: {
		model.PaymentStatusAuthorized, model.PaymentStatusCaptured, model.PaymentStatusFailed, model.PaymentStatusCanceled,
	},
	model.PaymentStatusAuthorized: {
		model.PaymentStatusCaptured, model.PaymentStatusCanceled, model.PaymentStatusFailed,
	},
	model.PaymentStatusCaptured: {
		model.PaymentStatusSettled, model.PaymentStatusPartiallyRefunded, model.PaymentStatusRefunded,
	},
	model.PaymentStatusSettled: {
		model.PaymentStatusPartiallyRefunded, model.PaymentStatusRefunded,
	},
	model.PaymentStatusPartiallyRefunded: {
		model.PaymentStatusPartiallyRefunded, model.PaymentStatusRefunded,
	},
}

// CanTransition reports whether moving a PaymentIntent from `from` to `to`
// is a legal state transition. A no-op transition (from == to) is legal only
// where explicitly listed above (currently just partially_refunded, whose
// amount can grow across multiple partial refunds) — every other state is a
// one-shot arrival, not a state to sit in and repeat.
func CanTransition(from, to string) bool {
	for _, next := range paymentTransitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

// IntentStatusFromChannel maps an adapter's outcome to the PaymentIntent
// status it implies. This is the single place that mapping happens — it
// previously existed as three duplicated inline switches in Confirm, Capture,
// and ApplyWebhookEvent. CanTransition is still the authority on whether
// applying the result is actually legal from the intent's current state.
func IntentStatusFromChannel(channelStatus string) string {
	switch channelStatus {
	case channel.StatusAuthorized:
		return model.PaymentStatusAuthorized
	case channel.StatusCaptured:
		return model.PaymentStatusCaptured
	case channel.StatusPending:
		return model.PaymentStatusPending
	default:
		return model.PaymentStatusFailed
	}
}

// webhookEventToStatus maps a normalized inbound WebhookEvent.Type to the
// PaymentIntent status it would apply — used only by the webhook path
// (ApplyWebhookEvent), which is a distinct namespace from the synchronous
// channel.Status* constants IntentStatusFromChannel maps.
var webhookEventToStatus = map[string]string{
	"payment.authorized": model.PaymentStatusAuthorized,
	"payment.captured":   model.PaymentStatusCaptured,
	"payment.failed":     model.PaymentStatusFailed,
}
