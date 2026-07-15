package biz

import kerrors "github.com/go-kratos/kratos/v2/errors"

// Gateway-specific typed errors. Callers use errors.Is()/kerrors.FromError()
// at the service layer to map these to the correct gRPC/HTTP status.
var (
	ErrMerchantNotFound = kerrors.NotFound("MERCHANT_NOT_FOUND", "merchant not found")
	ErrMerchantInvalid  = kerrors.BadRequest("MERCHANT_INVALID", "merchant name, defaultCountry and defaultCurrency are required")
	ErrStoreNotFound    = kerrors.NotFound("STORE_NOT_FOUND", "store not found")
	ErrStoreInvalid     = kerrors.BadRequest("STORE_INVALID", "merchantId and name are required")

	ErrAPIKeyNotFound = kerrors.NotFound("API_KEY_NOT_FOUND", "API key not found")
	ErrAPIKeyInvalid  = kerrors.Unauthorized("API_KEY_INVALID", "missing or invalid API key")

	ErrChannelNotFound          = kerrors.NotFound("CHANNEL_NOT_FOUND", "channel not found")
	ErrChannelInvalid           = kerrors.BadRequest("CHANNEL_INVALID", "name and kind are required")
	ErrChannelKindUnknown       = kerrors.BadRequest("CHANNEL_KIND_UNKNOWN", "no adapter registered for this channel kind")
	ErrChannelCredentialInvalid = kerrors.BadRequest("CHANNEL_CREDENTIAL_INVALID", "one or more credential fields are missing or malformed for this channel kind")
	ErrChannelCapabilityInvalid = kerrors.BadRequest("CHANNEL_CAPABILITY_INVALID", "supported methods/regions/currencies must be a subset of what this channel kind can support")
	ErrChannelInUse             = kerrors.New(409, "CHANNEL_IN_USE", "this channel is still referenced by one or more routing rules")
	ErrChannelHasHistory        = kerrors.New(409, "CHANNEL_HAS_HISTORY", "this channel has payment history; disable it instead of deleting")

	ErrRoutingRuleNotFound            = kerrors.NotFound("ROUTING_RULE_NOT_FOUND", "routing rule not found")
	ErrRoutingRuleInvalid             = kerrors.BadRequest("ROUTING_RULE_INVALID", "region, methodType and channelChain are required")
	ErrRoutingChainChannelNotFound    = kerrors.BadRequest("ROUTING_CHAIN_CHANNEL_NOT_FOUND", "channel chain references a channel that does not exist")
	ErrRoutingChainCapabilityMismatch = kerrors.BadRequest("ROUTING_CHAIN_CAPABILITY_MISMATCH", "channel chain includes a channel that does not support this rule's method/region/cross-border scope")
	ErrRoutingChainMixedMode          = kerrors.BadRequest("ROUTING_CHAIN_MIXED_MODE", "channel chain mixes sandbox and live channels; a chain must be entirely sandbox or entirely live")

	ErrNoEligibleChannel = kerrors.New(422, "NO_ELIGIBLE_CHANNEL", "no configured channel can process this payment method/region/cross-border combination")

	ErrPaymentIntentNotFound  = kerrors.NotFound("PAYMENT_INTENT_NOT_FOUND", "payment intent not found")
	ErrPaymentIntentInvalid   = kerrors.BadRequest("PAYMENT_INTENT_INVALID", "storeId, amount and methodType are required")
	ErrPaymentStateInvalid    = kerrors.BadRequest("PAYMENT_STATE_INVALID", "payment intent is not in a state that allows this operation")
	ErrIdempotencyKeyRequired = kerrors.BadRequest("IDEMPOTENCY_KEY_REQUIRED", "idempotencyKey is required")

	ErrRefundInvalid  = kerrors.BadRequest("REFUND_INVALID", "refund amount exceeds the capturable/refundable balance")
	ErrRefundNotFound = kerrors.NotFound("REFUND_NOT_FOUND", "refund not found")

	ErrChannelCallFailed = kerrors.New(502, "CHANNEL_CALL_FAILED", "the payment channel rejected or failed to process this call")

	ErrForbidden        = kerrors.Forbidden("FORBIDDEN", "insufficient role for this action")
	ErrUnauthorized     = kerrors.Unauthorized("UNAUTHORIZED", "missing or invalid credentials")
	ErrUserNotFound     = kerrors.NotFound("USER_NOT_FOUND", "admin user not found")
	ErrRoleInvalid      = kerrors.BadRequest("ROLE_INVALID", "role must be one of owner/admin/member/viewer")
	ErrAdminKeyNotFound = kerrors.NotFound("ADMIN_KEY_NOT_FOUND", "admin key not found")

	ErrWebhookSignatureInvalid = kerrors.Unauthorized("WEBHOOK_SIGNATURE_INVALID", "webhook signature verification failed")
	ErrWebhookChannelUnknown   = kerrors.NotFound("WEBHOOK_CHANNEL_UNKNOWN", "no channel configured for this webhook path")
)
