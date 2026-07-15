# D05 · Webhooks & Event Bus

> [中文版](../zh-CN/design/05-webhooks-and-eventbus.md) · Part of the [payment-gateway documentation suite](../README.md) · Phase: P0

## Context

Two distinct webhook directions exist and are easy to conflate: **inbound** (a PSP telling this gateway a payment/refund status changed) and **outbound** (this gateway telling a merchant's own backend the same thing, in one normalized format regardless of which channel handled the transaction). ai-gateway's `internal/biz/eventbus` already solved the outbound half generically (durable log + per-sink cursor + backoff); this design reuses it directly.

## Decision

**Inbound** (`internal/biz/webhook.go` + `internal/service/webhook.go`): `POST /webhooks/{channelId}` is a plain (non-proto) HTTP route — a PSP's webhook payload shape is that PSP's, not ours to define in a `.proto` file. `WebhookUseCase.HandleWebhook` looks up the channel, calls its adapter's `VerifyWebhook(cfg, r, body)` (Stripe: real HMAC signature check via `webhook.ConstructEvent`; mocks: no-op, documented as a TODO), then `ParseWebhookEvent(body)` to get a normalized `channel.WebhookEvent{Type, ChannelReference, Status, ...}`, then hands off to `PaymentUseCase.ApplyWebhookEvent` (the same entry point the lifecycle's async path uses — see [D02](02-payment-lifecycle-and-ledger.md)).

**Outbound** (`internal/biz/eventbus/`): `Bus.Publish(eventType, merchantID, payload)` is non-blocking (a full queue drops the event with a warning — an outbound notification isn't a payment-safety guarantee, the ledger and payment-intent status are) and persists every event to `pay_event_log` via one writer goroutine. `WebhookSink` (`internal/biz/eventbus/webhook_sink.go`) polls forward from its own saved cursor (`pay_event_cursors`) and POSTs an HMAC-SHA256-signed payload (`X-Payment-Gateway-Signature`) to every enabled `PayMerchantWebhookEndpoint` for that merchant; a delivery failure pauses that sink's cursor advance until the next poll rather than dropping the event.

**Event types**: `payment.succeeded`/`payment.failed`/`refund.succeeded`/`refund.failed` (`internal/data/model/webhook_event.go`), published from `PaymentUseCase.recordLedgerAndEvent` and the refund path.

## Consequences

- Signature verification on inbound *mock* channel webhooks is a documented no-op (`MockAdapter.VerifyWebhook`) — fine for local dev/testing against the mock adapters, but a real integration must implement real verification before going to production, exactly as the interface contract implies.
- No dead-letter queue or max-retry cutoff exists on the outbound side yet — a permanently-unreachable merchant endpoint pauses that sink's cursor forever (subsequent events queue up behind it rather than being skipped). Acceptable for P0; a merchant-configurable retry/backoff policy is a P2 item (see [03-roadmap.md](../03-roadmap.md)).
