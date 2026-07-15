# D01 · Channel Adapters & Routing

> [中文版](../zh-CN/design/01-channel-adapters-and-routing.md) · Part of the [payment-gateway documentation suite](../README.md) · Phase: P0

## Context

payment-gateway needs to accept payment through structurally different backends — a card acquirer (Stripe), regional wallets (Alipay/WeChat Pay/PayPal), a card network with no cross-border reach on its own (UnionPay), a specialist that exists specifically to handle cross-border settlement, and a crypto processor. ai-gateway solved the analogous problem (many AI providers, one calling convention) with a provider→model index and a Redis-backed circuit breaker (`backend/internal/biz/router.go`). This design ports that pattern rather than reinventing it.

## Decision

**`ChannelAdapter` interface** (`internal/biz/channel/adapter.go`): every channel kind implements `Authorize`/`Capture`/`Void`/`Refund`/`QueryStatus`/`VerifyWebhook`/`ParseWebhookEvent`, plus a pure `Capabilities(cfg) Capabilities` method declaring what it supports:

```go
type Capabilities struct {
    SupportedMethods        []MethodType
    SupportedRegions        []string // ISO country codes, or "*"
    SupportedCurrencies     []string
    SupportsCrossBorder     bool
    SupportedIssuingRegions []string
}
```

A `Registry` (same file) maps a channel *kind* string (`model.ChannelKindStripe`, etc.) to its adapter implementation — registered once in `cmd/server/wire.go`'s `provideChannelRegistry`. Adding a channel kind means implementing the interface and adding one `Register` call; routing code never changes.

**Routing** (`internal/biz/routing_admin.go`): a `RoutingRule` is `scope(merchant|global) × region × method_type × cross_border_scope → ordered channel-ID chain`. `ResolveChannelChain` picks the most specific matching rule (merchant-scoped over global, exact region over `"*"`, a specific cross-border scope over `"any"`, then lowest `priority` number) and returns its chain.

**Failover/circuit breaking** (`internal/biz/router.go`): a direct port of ai-gateway's Redis Lua breaker state machine (`TryPass`/`ReportResult`, closed→open→half-open, same thresholds), re-keyed by channel ID (string) instead of provider ID (uint), with a single weighted-random ordering strategy — `least_latency`/`least_cost` were deliberately not ported (P0 scope cut, see Consequences).

**Failover boundary**: `PaymentUseCase.ConfirmPaymentIntent` (`internal/biz/payment.go`) only fails over across candidates when the channel call itself errors (a transport/API failure — that channel never gave the customer a verdict). Once a channel round-trips successfully, whatever verdict it returns (authorized/pending/declined) is committed — no failover on a business decline, mirroring ai-gateway's streaming-commit rule (never rewrite a decision the customer has already seen).

## Consequences

- Card networks (Visa/Mastercard/Amex/UnionPay) are not separate `MethodType`s — they're a `card_network` attribute *reported by the channel after authorization* (`AuthorizeResult.CardNetwork`), since the gateway doesn't choose the network, the card does.
- `least_latency`/`least_cost` routing strategies from ai-gateway's router were not ported — channel selection here is driven by capability match + weighted-random + breaker health only. Revisit if operators need cost-aware routing across multiple channels supporting the same method/region.
- Redis is a soft dependency: a down Redis fails the breaker open (every channel "healthy") rather than blocking checkout — see `internal/data/data.go`'s short `DialTimeout`/`MaxRetries` tuning, added specifically so this fail-open path stays fast (a real incident found during this build: an unreachable Redis burning ~9s of retries was enough to blow through the HTTP server's own request timeout before the fail-open path even engaged).
