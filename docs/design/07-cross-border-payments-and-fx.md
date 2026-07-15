# D07 · Cross-Border Payments & FX

> [中文版](../zh-CN/design/07-cross-border-payments-and-fx.md) · Part of the [payment-gateway documentation suite](../README.md) · Phase: P0 (self-quoted FX: P2, not planned by default)

## Context

A customer paying with a foreign-issued card (or a merchant selling across a border) is a genuinely different problem from "which region shows which payment methods" — the latter is a UX/availability question, the former is a compliance and settlement-routing question. Conflating them was an early mistake in this design's own history (see the plan's revision log) and this document exists specifically to keep the distinction explicit in code.

## Decision

**Determination** (`internal/biz/binlookup.go`): `IsCrossBorder(cardIssuingCountry, merchantCountry)` is a simple inequality check — the interesting part is *where the issuing country comes from*. Priority order: (1) the channel's own card metadata after authorization (Stripe returns `ChargePaymentMethodDetailsCard.Country` — see `stripePIToAuthorizeResult` in `internal/biz/channel/stripe.go`), (2) `LookupCardIssuingCountry`'s small illustrative BIN-prefix table as a fallback for channels that don't supply this. An unknown issuing country defaults to **not** cross-border — a conservative choice that routes to the cheaper domestic chain rather than assuming the more expensive cross-border path, logged so operators can tighten the fallback table over time.

**Two-pass cross-border resolution**: `ConfirmPaymentIntent` (`internal/biz/payment.go`) resolves the routing chain using whatever issuing-country information is available *before* the channel call (often none, for a fresh token), then re-resolves `IsCrossBorder` a second time *after* the channel responds with real card metadata — the persisted `is_cross_border` flag reflects the authoritative post-authorization value, even though routing itself had to make its channel-selection decision with whatever was known at confirm time.

**Capability-based channel filtering** (see [D01](01-channel-adapters-and-routing.md)): a `ChannelAdapter`'s `Capabilities.SupportsCrossBorder` and `SupportedIssuingRegions` gate whether the router even considers it for a cross-border transaction. The mock `cross_border_specialist` channel kind (`internal/biz/channel/mock.go`) exists specifically to model an Airwallex/LianLian/PingPong-shaped acquirer that already holds cross-border settlement/FX licenses — a `RoutingRule` with `cross_border_scope = cross_border_only` should point at a channel like this rather than a domestic-only one.

**FX delegation**: `CaptureResult.SettlementAmount`/`SettlementFxRate` (`internal/biz/channel/adapter.go`) are whatever the channel reports — the gateway never quotes its own exchange rate. `PayPaymentIntent.SettlementAmountMinor`/`SettlementCurrency`/`SettlementFxRate` (`internal/data/model/payment_intent.go`) record the channel's figures verbatim; the ledger entry for a capture carries both the original transaction amount/currency and the channel-reported settlement amount/currency side by side, rather than forcing a single-currency conversion.

**Compliance pass-through**: `PaymentIntent.purpose_code` (proto + `PayPaymentIntent.PurposeCode`) is an optional field a merchant can supply at creation, threaded through to the channel — some jurisdictions' cross-border payment pilots require a declared transaction purpose for the channel's own foreign-exchange reporting. The gateway transmits it; the reporting obligation itself sits with the licensed channel.

## Consequences

- The BIN-lookup fallback table is genuinely small and illustrative (`internal/biz/binlookup.go`'s own doc comment says so) — it is not a substitute for a real BIN database. Operators relying on channels that don't supply card-issuing metadata should plug in a real BIN provider behind `LookupCardIssuingCountry`, not assume the shipped table is production-grade.
- No self-quoted FX/unified-settlement-currency mode exists, and none is planned by default — a merchant wanting to see every transaction in one currency regardless of channel would need to build that reporting layer themselves from the per-transaction settlement fields this gateway already records, or wait for a P2 revisit if enough demand emerges.
