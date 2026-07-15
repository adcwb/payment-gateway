# D11 · ai-gateway Integration

> [中文版](../zh-CN/design/11-ai-gateway-integration.md) · Part of the [payment-gateway documentation suite](../README.md) · Phase: P1

## Context

payment-gateway was commissioned partly to give the sibling [ai-gateway](https://github.com/adcwb/ai-gateway) project a real payment backend for prepaid balance recharge (ai-gateway's D03 billing design lists "payment gateways" as a 🔴 designed-only capability). This document specifies how that integration should work — **no code changes were made in the ai-gateway repository as part of this build**; this is forward-looking design for a future PR there.

## Decision (proposed)

**Direction of integration**: ai-gateway is a *client* of payment-gateway's `PaymentService`, not the other way around. ai-gateway's `BillingManager` (`ai-gateway/internal/biz/billing.go`) would gain a new recharge path that:

1. Calls `payment.v1.PaymentService/CreatePaymentIntent` (gRPC, since both services are Go and gRPC is the lower-overhead transport for a server-to-server call — see [D01](01-channel-adapters-and-routing.md)'s framing of "real gRPC" as this project's differentiator from ai-gateway's own gRPC-as-client-only pattern) with the recharge amount and the tenant's region, authenticated with a merchant API key provisioned for ai-gateway itself.
2. Surfaces the returned `client_secret` (for card-based recharge, Stripe's client-side confirmation) or redirect flow (for wallet methods) to ai-gateway's own console.
3. Registers a webhook endpoint (`PayMerchantWebhookEndpoint`, see [D05](05-webhooks-and-eventbus.md)) pointing at a new ai-gateway route, e.g. `POST /ai/gateway/billing/payment-webhook`.
4. On receiving a `payment.succeeded` event, calls `BillingManager`'s existing ledger-credit path (the same one manual recharge already uses) with the settled amount — idempotent on the event's payment intent ID, reusing ai-gateway's existing idempotent ledger entry pattern.

**Why gRPC, not HTTP, for this specific call**: it's an internal service-to-service call between two Go binaries the same operator controls — no browser involved, no need for JSON's human-readability, and it's the one call in this entire system where using `payment.v1`'s native gRPC transport (rather than its HTTP mirror) actually matters for the stated "real gRPC support" requirement this project was built to satisfy.

**Merchant identity**: ai-gateway would be provisioned as one `PayMerchant` (its own tenant in payment-gateway's data model), with one `PayStore` per ai-gateway deployment environment (e.g. "ai-gateway-prod", "ai-gateway-staging") if multiple environments share one payment-gateway instance.

## Consequences

- This is a design document, not a shipped feature — implementing it requires a corresponding PR in the `ai-gateway` repository (new billing recharge handler, new webhook route, new gRPC client dependency on `payment-gateway/api/payment/v1`) that has not been written.
- Cross-border considerations apply here too: an ai-gateway tenant recharging from a foreign card is exactly the cross-border case [D07](07-cross-border-payments-and-fx.md) describes — ai-gateway's own billing currency handling would need to reconcile against whatever settlement currency payment-gateway's channel reports, not assume its recharge always lands in the tenant's nominal currency.
