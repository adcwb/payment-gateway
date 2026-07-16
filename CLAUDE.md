# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

A self-hosted **payment orchestration layer**: one Go binary (Kratos framework) puts a unified API, region/cross-border-aware routing with failover, a double-entry ledger, and a normalized webhook/event bus in front of multiple payment channels (Stripe live; Alipay/WeChat Pay/PayPal/UnionPay/a cross-border specialist/a crypto processor as mock adapters). The product rationale and what's implemented vs. mocked vs. designed-only lives in `docs/` — read `docs/02-gap-analysis.md` before assuming a feature is real. Full design docs are under `docs/design/*.md` (English authoritative, `docs/zh-CN/` is a mirror).

Three independently-buildable components:
- `backend/` — the Go gateway (proto-first gRPC + HTTP, Wire DI, GORM, Redis)
- `frontend/` — React + TypeScript merchant console (Vite), embedded into the Go binary at `/console/`
- `checkout-widget/` — framework-agnostic TS snippet merchants embed on their own checkout page

## Commands

```bash
# backend — tests run fully offline (miniredis + in-memory SQLite, no external services)
cd backend
go build ./cmd/server
go vet ./...
go test ./...
go test -run TestName ./internal/biz/...     # single test
go test -race ./...                           # CI also runs with -race
golangci-lint run ./...
wire ./cmd/server                             # regenerate DI after changing a ProviderSet; commit wire_gen.go

# proto (edit api/payment/v1/*.proto, then regenerate gRPC/HTTP/OpenAPI code)
make proto

# frontend
cd frontend
npm install
npm run dev          # dev server on :5174, proxies /v1 to :8090
npm run build         # tsc -b && vite build — this is also the CI type-check gate (no separate test suite yet)

# checkout-widget
cd checkout-widget
npm install
npm run build         # UMD + ESM bundle

# whole-project build (console -> embed -> single Go binary), from repo root
make all && make run
make docker           # all-in-one image
```

Backend config: `backend/configs/config.yaml`, every key overridable via `PAYGW_*` env vars (`internal/conf/conf.go` `ApplyEnvOverrides`). `backend/configs/config.local.yaml` is gitignored and holds real credentials for local dev — never commit it, never put real secrets in `config.yaml`.

## Architecture

### Backend layering (strictly enforced)

`internal/biz` → `internal/service` → API surface, with `internal/data` as the persistence boundary:

- **`biz`** holds business rules and domain logic. **Never imports `service` or `data` types directly into its public signatures** — it depends on repository interfaces it defines itself, implemented by `data`.
- **`service`** only decodes/encodes: translates proto request/reply messages to/from `biz` calls. One file per proto service (`auth.go`, `channel.go`, `merchant.go`, `payment.go`, `routing.go`, `webhook.go`) plus `convert.go` for proto↔domain shape conversion.
- **`data`** only touches the database and Redis. Migrations are additive only (new columns/tables); register new models in `data.autoMigrate`. A destructive schema change needs a design-doc decision first, not just a migration.

Proto (`api/payment/v1/*.proto`) is the source of truth for `PaymentService`/`ChannelService`/`RoutingService`/`MerchantService`/`AuthService` — edit the `.proto`, run `make proto`, then implement in `internal/service/`. Inbound PSP webhooks are a plain HTTP handler instead (the payload shape is channel-specific, not ours to define).

Business errors are `kerrors` sentinels declared in `internal/biz/errors.go` — never bare `fmt.Errorf` strings crossing a layer boundary, so callers can branch on error identity rather than string-matching.

Every new component gets a `NewXxx` constructor wired into the relevant Wire `ProviderSet`; after adding one, run `wire ./cmd/server` and commit the regenerated `wire_gen.go` alongside your change.

### Domain model

```
Merchant/Store  — who is being paid; scoping for API keys, channels, routing rules
PaymentIntent   — the domain core: one checkout, one lifecycle, sole business-state authority
PaymentAttempt  — one row per channel candidate tried for an intent (the routing-decision trace)
RoutingRule     — declarative match (region × method × cross-border scope) → ordered channel chain
PayChannel      — one configured PSP/wallet/crypto account: encrypted credentials + capability bits
ChannelAdapter  — stateless protocol translator for one channel kind; owns no state
Webhook (in)    — a channel's async voice, normalized to an internal WebhookEvent
EventBus (out)  — durable, HMAC-signed merchant notification log (fail-open by design)
Ledger          — append-only journal of money movements
```

- **Adapters never own state.** A `ChannelAdapter` (`internal/biz/channel/`) declares its capability bits (`SupportedMethods`, `SupportedRegions`, `SupportedCurrencies`, `SupportsCrossBorder`, `SupportedIssuingRegions`) and returns an outcome; it has no reference to the `PaymentIntent` and no way to write one. The routing engine (`internal/biz/router.go`) filters candidate channels by those capability bits plus a Redis-backed circuit breaker and weighted failover shared across instances — implementing a new channel means implementing the interface and declaring its capabilities, not touching routing code. `internal/biz/channel/stripe.go` is the real reference implementation; `mock_*.go` files are the expected shape for a not-yet-wired channel.
- **Legal state transitions for `PaymentIntent`** go through one authoritative transition table (`internal/biz/lifecycle.go`), not scattered inline checks — this is what closes gaps like a late/replayed webhook resurrecting a refunded intent. Any new write path touching `PaymentIntent.status` must go through it.
- **Cross-border detection** comes from the channel's own card metadata (BIN-table fallback otherwise, `internal/biz/binlookup.go`) — never self-quoted, and cross-border traffic is routed only to channels holding the relevant settlement/FX license.
- **PCI scope**: this service never receives, stores, or logs a raw PAN/CVV — anywhere, not in a struct field, a log line, an audit row, or a re-emitted webhook payload. Only channel tokens, card brand, last-4, and issuing country. Card data is tokenized client-side by the channel's own SDK.
- **Redis keys** are prefixed `pay:gw:`, built from parameterized `const ...Fmt` format strings — follow that convention for any new key.

### Console embedding

The frontend is not a separate deployable — `make embed` copies `frontend/dist` into `backend/internal/console/dist` (gitignored except a placeholder `index.html`), which the Go binary serves at `/console/` via `go:embed`. `make all` runs the full web → embed → backend chain; CI (`build-binary` job) does the same on every push to `master`.

### Frontend console

Hand-rolled React + CSS design system — **no Tailwind/Ant Design/MUI/component-library dependency**, by deliberate decision (see `docs/superpowers/specs/2026-07-16-console-redesign-design.md` for the full rationale and the architecture review that rejected a heavier stack). Two build-time font packages (`@fontsource-variable/*`) are the only additions beyond React/react-router-dom.

- `src/styles/` — design tokens (`tokens.css`, light+dark CSS variables), `base.css` (reset), `layout.css` (shell), `components.css` (every component's styles), `pages.css`. `src/styles.css` is just the `@import` aggregator.
- `src/components/ui/` — one file per primitive (Button, Badge, Table, Drawer, Dialog, Menu, Toast, EmptyState, Skeleton, Toolbar, Field, Tabs, Avatar…), barrel-exported from `src/components/ui/index.ts`. Dialog/Drawer are native `<dialog>` (progressive `@starting-style` animation, closing driven by a `data-closing` attribute — see `components/ui/dialogAnimation.ts`); Menu is built on the native `popover` attribute, driven imperatively via refs since React's JSX types don't cover the Popover API yet.
- `src/layout/` — `Sidebar`, `Header`, `AccountMenu` (one shared component instance in both places), `nav.ts` (single source of truth for navigation, flattened for the Header's route→page-name lookup).
- `src/theme.tsx` — `ThemeProvider`/`useTheme`, `light | dark | system`, persisted to `localStorage["paygw_theme"]`; kept in sync with the anti-flash inline script in `index.html` (same storage key, same system-preference fallback — if you change one, change the other).
- Every page follows the same template: Page Title → Description → Toolbar (search/filter + primary action) → Table (or `EmptyState`/`TableSkeleton`). Create/Edit always opens a `Drawer`; destructive actions and one-time secret reveal always use a `Dialog`. A Drawer's backdrop click does **not** close it (avoids losing a half-filled form); a Dialog's does.
- The console is a pure client of the documented management API — **no private endpoints**.
- All user-facing strings go through `src/i18n.ts`, a dependency-free `{ en, zh }` dict (`t(key, lang)`) — both languages required for every key, keep them that way rather than reaching for an i18n library.
- Search/filter/pagination: only `ListMerchants` and `ListPaymentIntents` support server-side `page`/`pageSize` (verified against `backend/api/openapi.yaml`), so Transactions is the only page with real pagination and a server-side status filter; every other list page filters client-side over the full fetched result set.

## Testing conventions

New `biz` logic ships with a unit test. Use `miniredis` for Redis behavior and in-memory SQLite (`glebarez/sqlite`, `SetMaxOpenConns(1)`) for DB behavior — this is why `go test ./...` needs no external services. CI additionally runs a Postgres smoke test (`postgres-smoke` job in `.github/workflows/ci.yml`) that boots the real binary against a live Postgres+Redis and probes `/readyz` plus auth enforcement.
