# Contributing to payment-gateway

Thanks for considering a contribution. This document covers the practical conventions; the *why* behind the architecture lives in [docs/](docs/README.md).

## Repository layout

- `backend/` — Go payment gateway (Kratos framework, proto-first gRPC + HTTP, Wire DI, GORM, Redis)
- `frontend/` — React + TypeScript merchant console (Vite)
- `checkout-widget/` — embeddable customer-facing checkout snippet (framework-agnostic TS)
- `docs/` — product & design documentation (English authoritative, `docs/zh-CN/` mirror)
- `deploy/` — docker-compose, Prometheus, Grafana, Helm chart

## Getting started

```bash
# backend: tests run fully offline (miniredis + in-memory SQLite)
cd backend
go test ./...
go build ./cmd/server

# regenerate proto code after editing api/payment/v1/*.proto
cd backend && make proto   # see backend/Makefile

# frontend
cd frontend
npm install
npm run dev        # dev server on :5174, /pay proxied to :8090
```

## Backend conventions (enforced in review)

These follow the Kratos layering rules described in [CLAUDE.md](CLAUDE.md):

1. **Proto is the source of truth** for `PaymentService`/`ChannelService`/`RoutingService`/`MerchantService`/`AuthService` — edit `api/payment/v1/*.proto`, regenerate, then implement in `internal/service/`. Inbound PSP webhooks are plain HTTP handlers (payload shape is channel-specific, not ours to define).
2. **Layering** — `biz` holds business rules and never imports `service`/`data`; `service` only decodes/encodes (gRPC or HTTP); `data` only touches DB/Redis.
3. **Errors** — business errors are `kerrors` sentinels in `internal/biz/errors.go`, never `fmt.Errorf` strings across layer boundaries.
4. **Wire DI** — every new component gets a `NewXxx` constructor added to the relevant `ProviderSet`; run `wire ./cmd/server` and commit `wire_gen.go`.
5. **Migrations are additive** — new columns/tables only; register models in `data.autoMigrate`. Destructive changes require a design-doc decision first.
6. **Never store PAN/CVV** — anywhere. Not in a struct field, not in a log line, not in an audit row, not in a webhook payload we re-emit. Only channel tokens, card brand, last-4, issuing country.
7. **Redis keys** — prefix `pay:gw:`, parameterized keys as `const ...Fmt` format strings.
8. **Tests** — new biz logic ships with unit tests. Use `miniredis` for Redis behavior and in-memory SQLite (`glebarez/sqlite`, `SetMaxOpenConns(1)`) for DB behavior.

## Adding a payment channel adapter

Implement the `biz/channel.ChannelAdapter` interface and declare its capability bits (`SupportedMethods`, `SupportedRegions`, `SupportedCurrencies`, `SupportsCrossBorder`, `SupportedIssuingRegions`) — the routing engine filters candidates by these, you don't need to touch routing code. See `internal/biz/channel/stripe.go` for a real reference implementation and `internal/biz/channel/mock_*.go` for the stub shape expected of not-yet-wired channels.

## Frontend conventions

- The console is a pure client of the documented management API — **no private endpoints**.
- Keep dependencies minimal; discuss before adding a UI library.
- All user-facing strings go through `src/i18n.ts` with both `en` and `zh` values.

## Docs discipline

If your change diverges from a design document in `docs/design/`, update the design in the same PR. Significant decision changes append a new ADR entry (Context → Options → Decision → Consequences) rather than rewriting the old one.

## Pull requests

- Keep PRs focused; separate refactors from behavior changes.
- CI must be green: `go vet`, `go test -race`, `golangci-lint`, frontend build, docker build.
- Reference the design doc or issue your change implements.

## Reporting security issues

Do **not** open a public issue — see [SECURITY.md](SECURITY.md).
