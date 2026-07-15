# 03 · Roadmap

> [中文版](zh-CN/03-roadmap.md) · Part of the [payment-gateway documentation suite](README.md)

Phased by capability, not calendar date. Each phase lists an exit criterion — the thing that must be true before moving on.

## P0 — Orchestration core (this initial build)

**Goal:** a merchant can accept a real Stripe card/Apple Pay/Google Pay payment, plus exercise the full lifecycle against mock channels for every other method family, with region/cross-border routing, a ledger, and webhooks — end to end, self-hosted, single binary.

- Merchant/store/API key hierarchy, admin auth (bootstrap token + admin key)
- `ChannelAdapter` interface + capability-based routing + circuit breaker
- Stripe adapter (card/Apple Pay/Google Pay) fully wired; five other channel kinds mocked to the same interface
- Payment lifecycle state machine + idempotency + double-entry ledger
- Inbound webhook verification/normalization + outbound merchant event bus
- Cross-border determination (channel-supplied card metadata + BIN fallback) driving routing
- Apple Pay domain verification + device-capability detection (client + server)
- Merchant console (channels, routing rules, transactions, refunds, users)
- Checkout widget (method eligibility + device narrowing)
- gRPC + HTTP dual transport, proto-first
- Compose/Helm deployment, CI (vet/test/lint/build/docker/postgres-smoke), release automation

**Exit criterion:** `go test ./...` green, a real Stripe test-mode card completes create→confirm→capture→refund through the HTTP API, and the console can perform every CRUD operation needed to configure that flow from a blank database.

## P1 — Production hardening

- Publishable-key scheme so the checkout widget never needs a merchant secret key client-side.
- A second real channel adapter (Alipay or PayPal) proving the adapter interface generalizes.
- Payment-specific Prometheus metrics (success rate by channel, latency, breaker state, cross-border volume by region) + a Grafana dashboard.
- RBAC enforcement scoped by merchant on list/read endpoints (today: open to any authenticated principal, same gap ai-gateway's own D04 carries at this stage).
- OIDC/SSO session login for the console (mirrors ai-gateway's D04).
- Reconciliation polling (`ChannelAdapter.QueryStatus`) to cover missed/delayed webhooks — the interface method exists, nothing calls it on a schedule yet.
- ai-gateway integration: ai-gateway becomes a gRPC client of `PaymentService` for balance top-up (see [D11](design/11-ai-gateway-integration.md)) — code changes land in the ai-gateway repository, not here.

## P2 — Scale and breadth

- Remaining real channel adapters (WeChat Pay, UnionPay, a cross-border specialist, a crypto processor) as operator sandbox credentials become available.
- Partial-capture / multi-capture support beyond the single full-or-partial capture already modeled.
- Merchant-configurable webhook retry/backoff policy (today: fixed poll interval, no exponential backoff tuning exposed).
- KYC/AML-aware merchant onboarding (today: plain CRUD).
- Optional self-quoted FX for merchants who want a unified settlement currency across channels (P0/P1 deliberately delegate FX entirely to the channel — see [D07](design/07-cross-border-payments-and-fx.md)).
