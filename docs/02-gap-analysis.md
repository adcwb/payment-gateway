# 02 · Gap Analysis

> [中文版](zh-CN/02-gap-analysis.md) · Part of the [payment-gateway documentation suite](README.md)

Honest inventory as of the initial (P0) build. Maturity: ✅ implemented + tested · 🟡 partial · 🔴 designed only.

| Capability | Status | Notes |
| --- | --- | --- |
| Merchant → Store → API key hierarchy | ✅ | `internal/biz/merchant.go`; SHA-256-hashed secrets, show-once plaintext |
| Payment Channel registry + capability bits | ✅ | `internal/biz/channel/adapter.go` + `channel_admin.go`; AES-256-GCM credentials at rest |
| Region + cross-border + method routing | ✅ | `internal/biz/routing_admin.go` (`ResolveChannelChain`) + `internal/biz/router.go` (breaker, weighted ordering) |
| Payment lifecycle state machine | ✅ | `internal/biz/payment.go`: created → confirm (routes + authorizes) → capture → settle; cancel/refund side paths |
| Idempotency | ✅ | `CreatePaymentIntent`/`RefundPayment` both dedupe on `idempotencyKey` via `INSERT ... ON CONFLICT DO NOTHING` |
| Double-entry-style ledger | ✅ | `internal/biz/ledger.go` — append-only, idempotent per (payment intent, entry type) |
| Cross-border determination | 🟡 | `IsCrossBorder`/`LookupCardIssuingCountry` (`internal/biz/binlookup.go`) — the BIN table is a small illustrative fallback, not a licensed BIN database; real deployments should rely on the channel's own card metadata (Stripe supplies this) and treat the table as a documented stopgap |
| Stripe channel adapter (card + Apple Pay + Google Pay) | ✅ | `internal/biz/channel/stripe.go` — real PaymentIntents API integration, sandbox-testable with a real Stripe test key |
| Alipay / WeChat Pay / PayPal / UnionPay / cross-border specialist / crypto processor adapters | 🔴 | `internal/biz/channel/mock.go` — implement the full `ChannelAdapter` interface and realistic capability bits, but always succeed; wiring a real merchant account into any of them requires that operator's own sandbox credentials, which this environment doesn't have |
| Inbound webhook verification + normalization | ✅ | `internal/biz/webhook.go` + per-adapter `VerifyWebhook`/`ParseWebhookEvent`; Stripe's is real (`webhook.ConstructEvent`), mocks accept unsigned payloads |
| Outbound merchant event bus | ✅ | `internal/biz/eventbus` — durable log + per-sink cursor + HMAC-signed webhook sink, ported from ai-gateway's `internal/biz/eventbus` |
| Apple Pay domain verification file | ✅ | Static route, `internal/service/webhook.go` `AppleDomainAssociationHandler` |
| Apple Pay/Google Pay device-capability detection | ✅ | `checkout-widget/src/apple-pay.ts` / `google-pay.ts` |
| Admin auth (bootstrap token + admin API key) | ✅ | `internal/biz/auth.go` + `internal/middleware/admin_auth.go` |
| OIDC/SSO session login | 🔴 | Documented in [D03](design/03-multi-tenancy-and-auth.md) as a P1 follow-up, mirroring ai-gateway's D04 — not implemented here |
| RBAC enforcement | 🟡 | Roles/ranks exist (`biz.Role`); list/read endpoints are open to any authenticated principal (same documented gap ai-gateway carries), only intended for named mutation actions in a future increment |
| Publishable-key scheme for the checkout widget | 🔴 | `GET /v1/checkout/methods` currently requires the same merchant secret key as every other `PaymentService` call — **not safe to embed client-side**. Documented in [D09](design/09-web-console-and-checkout-widget.md) and the checkout-widget's own README |
| Merchant console (Vite + React + TS) | ✅ | Dashboard, Merchants/Stores, API Keys, Channels, Routing Rules, Transactions (+ refund action), Users & Admin Keys |
| Checkout widget | 🟡 | Method-eligibility fetch + device-capability narrowing + button rendering; does not yet drive an actual Stripe Elements/Payment Request mount (left to the host page per its README) |
| gRPC + HTTP dual transport | ✅ | Proto-first (`api/payment/v1/*.proto`), Kratos native `transport/grpc` + `transport/http`, one implementation registers on both |
| Metrics / tracing | 🟡 | Default Prometheus Go runtime metrics only (`promhttp.Handler()`); no payment-specific business metrics (success rate, channel latency, breaker state) yet — see [D08](design/08-observability.md) |
| Multi-DB (mysql/postgres/sqlite) | ✅ | Same `openDialector` pattern as ai-gateway |
| Deployment (compose + Helm) | ✅ | `deploy/compose`, `deploy/helm/payment-gateway` |
| CI (vet/test/lint/frontend/checkout-widget/docker/postgres-smoke) | ✅ | `.github/workflows/ci.yml` |
| Release (cross-compile + GHCR + GitHub Release) | ✅ | `.github/workflows/release.yml` |
| ai-gateway integration | 🔴 | Design only — see [D11](design/11-ai-gateway-integration.md); no code changes made in the ai-gateway repository as part of this build |
| KYC/AML merchant onboarding | 🔴 | Merchant creation is plain CRUD, no identity verification pipeline |
| Self-quoted FX / unified settlement currency | 🔴 | Deliberately out of scope — see [D07](design/07-cross-border-payments-and-fx.md) |

## What to close next

Prefer closing a 🟡 row before starting a 🔴 one:

1. Publishable-key scheme (unblocks safe checkout-widget embedding).
2. A second real channel adapter (Alipay or PayPal, whichever has developer sandbox access) to prove the adapter interface generalizes beyond Stripe.
3. Payment-specific Prometheus metrics + a Grafana dashboard.
4. RBAC enforcement on list/read endpoints, scoped by merchant.
