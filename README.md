# payment-gateway

> 中文说明见 [README.zh-CN.md](README.zh-CN.md)

A self-hosted **payment orchestration layer** written in Go. One binary puts a unified API, region- and cross-border-aware routing with failover, a double-entry ledger, and a normalized webhook/event bus between your applications and every payment channel you accept — cards (Visa/Mastercard/Amex/UnionPay), Apple Pay/Google Pay, regional wallets (Alipay/WeChat Pay/PayPal), and crypto.

**Docs:** [Product vision](docs/01-product-vision.md) · [Gap analysis](docs/02-gap-analysis.md) · [Roadmap](docs/03-roadmap.md) · [Design suite](docs/README.md)

## Features

- **Payment orchestration, not acquiring** — never receives, stores, or logs a raw card number/CVV; card data is tokenized client-side by the underlying channel's own SDK, keeping a correctly-configured deployment at PCI **SAQ-A** ([design](docs/design/04-security-and-pci-scope.md))
- **Capability-based channel routing** — a `ChannelAdapter` declares what it supports (methods/regions/currencies/cross-border/issuing regions); the router filters by region + payment method + cross-border status, with a Redis-backed circuit breaker and weighted failover shared by all instances ([design](docs/design/01-channel-adapters-and-routing.md))
- **Cross-border aware** — determines whether a transaction crosses a border from the channel's own card metadata (BIN-table fallback otherwise), and routes cross-border traffic to channels that actually hold the settlement/FX licenses for it rather than forcing it through a domestic-only acquirer; FX rate/settlement amount is always what the channel reports, never self-quoted ([design](docs/design/07-cross-border-payments-and-fx.md))
- **Stripe adapter** (real integration) covering cards + Apple Pay + Google Pay in one code path, since both wallets tokenize as a card `PaymentMethod` on Stripe's side ([design](docs/design/06-wallet-tokens-apple-google-pay.md)); Alipay/WeChat Pay/PayPal/UnionPay/a cross-border specialist/a crypto processor ship as fully-interfaced mock adapters ready for real credentials
- **Payment lifecycle & ledger** — idempotent create→confirm→capture→settle state machine, partial capture/refund, an append-only double-entry-style ledger ([design](docs/design/02-payment-lifecycle-and-ledger.md))
- **Webhooks & events** — per-channel inbound signature verification/normalization, plus a durable outbound event bus (HMAC-signed) to merchant-configured endpoints, ported from the sibling ai-gateway's own event bus design ([design](docs/design/05-webhooks-and-eventbus.md))
- **Multi-tenancy** — merchant → store → API key hierarchy, RBAC roles, bootstrap admin token + admin API keys ([design](docs/design/03-multi-tenancy-and-auth.md))
- **gRPC + HTTP, proto-first** — one implementation registers on both a native Kratos gRPC server and its HTTP/JSON mirror, generated from `api/payment/v1/*.proto`
- **Merchant console** — a hand-rolled React SPA (no UI-framework dependency — CSS design tokens, native `<dialog>`/`popover`-based components, light/dark mode) embedded in the binary at `/console/`: merchants/stores, API keys, payment channels, routing rules, transactions (with refund), admin users, admin API keys — maintained under [`frontend/`](frontend/)
- **Checkout widget** — an embeddable, framework-agnostic TypeScript snippet that renders eligible payment methods (narrowed by on-device Apple Pay/Google Pay capability checks) for a merchant's own checkout page — maintained under [`checkout-widget/`](checkout-widget/)
- **Multi-database** — MySQL (recommended for production), PostgreSQL, SQLite (demo/tests)

## Repository layout

```text
├── backend/          # Go gateway (Kratos, proto-first gRPC+HTTP): channels, routing, ledger, webhooks, console embed
├── frontend/         # React + TypeScript merchant console (Vite)
├── checkout-widget/  # embeddable customer-facing checkout snippet (framework-agnostic TS)
├── docs/             # Product & design documentation (EN + zh-CN)
├── deploy/           # docker-compose stack, Prometheus & Grafana provisioning, Helm chart
└── Dockerfile        # Multi-stage: console build → Go build → runtime image
```

## Quick start

### docker compose (recommended)

```bash
git clone https://github.com/adcwb/payment-gateway.git
cd payment-gateway/deploy/compose
docker compose up -d
# with Prometheus + Grafana:
docker compose --profile observability up -d
```

The gateway listens on `:8090` (REST API + webhooks + console), `:9100` (gRPC), and `:9091` (metrics). **Change `PAYGW_ADMIN_TOKEN` and `PAYGW_ENCRYPTION_KEY` in `docker-compose.yml` before any real use.**

### From source

```bash
# backend only (console shows a placeholder page)
cd backend && go build -o server ./cmd/server && ./server -conf configs/config.yaml

# full build: console + embed + server
make all && make run
```

### First payment (against a mock channel — no real PSP account needed)

```bash
ADMIN="Authorization: Bearer change-this-admin-token"

# 1. register a merchant + store
curl -X POST localhost:8090/v1/merchants -H "$ADMIN" -H 'Content-Type: application/json' \
  -d '{"name": "Acme Store", "defaultCountry": "US", "defaultCurrency": "USD"}'
curl -X POST localhost:8090/v1/stores -H "$ADMIN" -H 'Content-Type: application/json' \
  -d '{"merchantId": "mch_...", "name": "Main Store"}'

# 2. register a channel (mock PayPal here; swap kind for CHANNEL_KIND_STRIPE + real credentials)
curl -X POST localhost:8090/v1/channels -H "$ADMIN" -H 'Content-Type: application/json' -d '{
  "name": "Test PayPal", "kind": "CHANNEL_KIND_PAYPAL",
  "supportedMethods": ["METHOD_TYPE_PAYPAL"], "supportedRegions": ["*"], "supportedCurrencies": ["*"]
}'

# 3. add a routing rule pointing at that channel
curl -X POST localhost:8090/v1/routing-rules -H "$ADMIN" -H 'Content-Type: application/json' -d '{
  "region": "*", "methodType": "METHOD_TYPE_PAYPAL", "crossBorderScope": "CROSS_BORDER_SCOPE_ANY",
  "channelChain": ["ch_..."], "priority": 0
}'

# 4. create a merchant API key (response contains the sk-pay-* plaintext — shown once)
curl -X POST localhost:8090/v1/api-keys -H "$ADMIN" -H 'Content-Type: application/json' \
  -d '{"merchantId": "mch_...", "name": "demo"}'

# 5. create → confirm → capture → refund a payment intent
KEY="Authorization: Bearer sk-pay-..."
curl -X POST localhost:8090/v1/payment-intents -H "$KEY" -H 'Content-Type: application/json' -d '{
  "storeId": "str_...", "amount": {"currency": "USD", "amountMinor": 1999},
  "methodType": "METHOD_TYPE_PAYPAL", "idempotencyKey": "demo-1"
}'
curl -X POST localhost:8090/v1/payment-intents/pi_.../confirm -H "$KEY" -H 'Content-Type: application/json' \
  -d '{"paymentMethodToken": "tok_demo"}'
curl -X POST localhost:8090/v1/payment-intents/pi_.../capture -H "$KEY" -d '{}'
curl -X POST localhost:8090/v1/payment-intents/pi_.../refunds -H "$KEY" -H 'Content-Type: application/json' \
  -d '{"idempotencyKey": "demo-refund-1", "reason": "requested_by_customer"}'
```

Open `http://localhost:8090/console/` and sign in with the admin token.

## Configuration

`backend/configs/config.yaml`, every key overridable via environment:

| Env | Purpose |
| --- | --- |
| `PAYGW_HTTP_ADDR` / `PAYGW_GRPC_ADDR` / `PAYGW_METRICS_ADDR` | listeners (default `:8090` / `:9100` / `:9091`) |
| `PAYGW_DB_DRIVER` / `PAYGW_DB_DSN` | `mysql` (recommended for production), `postgres`, `sqlite` |
| `PAYGW_REDIS_ADDR` / `PAYGW_REDIS_PASSWORD` | Redis (routing/breaker state) |
| `PAYGW_ENCRYPTION_KEY` | **exactly 32 bytes** — encrypts channel credentials at rest |
| `PAYGW_ADMIN_TOKEN` | management API bearer token; empty = open (dev only, warning logged) |
| `PAYGW_APPLE_PAY_DOMAIN_ASSOCIATION_FILE` | path to Apple's issued domain verification file |

Tables are created automatically on startup (additive GORM auto-migration).

## API surface

- **Payment plane** (`Authorization: Bearer sk-pay-*`, or a management credential for read-only oversight — see [D03](docs/design/03-multi-tenancy-and-auth.md)): `POST /v1/payment-intents`, `POST /v1/payment-intents/{id}/confirm`, `POST /v1/payment-intents/{id}/capture`, `POST /v1/payment-intents/{id}/cancel`, `POST /v1/payment-intents/{id}/refunds`, `GET /v1/payment-intents/{id}`, `GET /v1/payment-intents`, `GET /v1/checkout/methods`. Every one of these is also a native gRPC method on `payment.v1.PaymentService`.
- **Management plane** (`Authorization: Bearer <admin token>` or an admin API key): merchants/stores/API keys, channels, routing rules, admin users/keys — CRUD via `payment.v1.{Merchant,Channel,Routing,Auth}Service`.
- **Webhooks**: `POST /webhooks/{channelId}` (inbound, per-channel signature verification), `GET /.well-known/apple-developer-merchantid-domain-association` (Apple Pay domain verification).
- **Ops** (no auth): `GET /healthz`, `GET /readyz` (pings the database), `GET /metrics`.

## Status & roadmap

This is the initial (P0) build — see [docs/02-gap-analysis.md](docs/02-gap-analysis.md) for an honest, code-grounded breakdown of what's implemented vs. mocked vs. designed-only, and [docs/03-roadmap.md](docs/03-roadmap.md) for what's next. Headline items not yet done:

| Area | Missing pieces |
| --- | --- |
| Checkout widget ([D09](docs/design/09-web-console-and-checkout-widget.md)) | Publishable-key scheme — `GET /v1/checkout/methods` still requires a merchant secret key, not safe to embed client-side yet |
| Channels ([D01](docs/design/01-channel-adapters-and-routing.md)) | Alipay/WeChat Pay/PayPal/UnionPay/a cross-border specialist/a crypto processor are mocked, not wired to real accounts (needs operator sandbox credentials) |
| Auth ([D03](docs/design/03-multi-tenancy-and-auth.md)) | OIDC/SSO session login, RBAC enforcement scoped by merchant |
| Observability ([D08](docs/design/08-observability.md)) | Payment-specific Prometheus metrics + Grafana dashboard |
| ai-gateway integration ([D11](docs/design/11-ai-gateway-integration.md)) | Design only — no code changes made in the ai-gateway repository |

Contributions welcome — each row has a full technical design behind it.

## Development

```bash
cd backend
go test ./...        # unit tests (miniredis + in-memory SQLite; no services needed)
go vet ./...
wire ./cmd/server    # regenerate DI after changing ProviderSets

cd ../frontend
npm run dev          # console dev server on :5174, proxying /v1 to :8090

cd ../checkout-widget
npm run build         # UMD + ESM bundle
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for conventions and [SECURITY.md](SECURITY.md) for vulnerability reporting (including this project's PCI scope statement).

## License

[MIT](LICENSE)
