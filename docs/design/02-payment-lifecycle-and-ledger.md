# D02 · Payment Lifecycle & Ledger

> [中文版](../zh-CN/design/02-payment-lifecycle-and-ledger.md) · Part of the [payment-gateway documentation suite](../README.md) · Phase: P0

## Context

A payment intent moves through distinct states before money actually settles, and every transition needs to be both idempotent (a retried client call or a replayed webhook must not double-charge or double-refund) and auditable (an append-only record of what happened, not just the current state).

## Decision

**State machine** (`internal/data/model/payment_intent.go`):

```
created → pending → authorized → captured/settled
                                → failed / canceled / expired
captured → refund_pending → partially_refunded → refunded
```

`CreatePaymentIntent` only reserves an ID + amount + region; it deliberately does **not** pick a channel yet, because routing needs the card's issuing country (from the client-side tokenization step) to determine `is_cross_border`. `ConfirmPaymentIntent` is where routing, channel selection, and the actual `Authorize` call happen (see [D01](01-channel-adapters-and-routing.md)) — a two-phase Create/Confirm split, deliberately mirroring Stripe's own PaymentIntent flow rather than inventing a new one.

**Idempotency**: `CreatePaymentIntent` and `RefundPayment` both require a caller-supplied `idempotencyKey` and check for an existing row before creating a new one (`internal/biz/payment.go`); a repeated call with the same key returns the original result rather than erroring or duplicating.

**Ledger** (`internal/biz/ledger.go`): one append-only `PayLedgerEntry` row per lifecycle transition (authorize/capture/settle/refund), each carrying its own idempotency key (`<intentID>:<entryType>` for lifecycle entries, `refund:<refundID>` for refunds) and written via `INSERT ... ON CONFLICT DO NOTHING` (GORM `clause.OnConflict`) — a retried webhook or a duplicate settlement attempt is silently absorbed rather than double-booked. This is deliberately *not* full double-entry T-accounts (debit/credit account pairs) — it's the same shape as ai-gateway's `BillingManager` ledger, an append-only accounting log good enough for reconciliation, not a general ledger system.

**Async confirmation**: wallet redirects, 3DS challenges, and crypto chain confirmations don't resolve synchronously. `PaymentUseCase.ApplyWebhookEvent` (`internal/biz/payment.go`) is the async counterpart to the synchronous Confirm/Capture calls — it looks a payment intent or refund up by `channel_reference` and folds in the channel's verdict, safe to call redundantly (a `payment.captured` event on an already-captured intent is a no-op).

## Consequences

- No reconciliation poller exists yet (`ChannelAdapter.QueryStatus` is implemented per-adapter but nothing calls it on a schedule) — a webhook that never arrives leaves an intent stuck in `pending`/`authorized` until an operator manually queries it. Tracked as a P1 item (see [03-roadmap.md](../03-roadmap.md)).
- Refund amount validation subtracts the sum of already-succeeded refunds from the captured amount (`internal/biz/payment.go`'s `RefundPayment`) rather than tracking a running "remaining refundable" column — correct, but means every refund does one extra `SUM()` query. Acceptable at this scale; revisit if refund volume ever makes this a hot path.
