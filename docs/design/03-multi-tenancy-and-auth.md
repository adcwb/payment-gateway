# D03 · Multi-Tenancy & Auth

> [中文版](../zh-CN/design/03-multi-tenancy-and-auth.md) · Part of the [payment-gateway documentation suite](../README.md) · Phase: P0 (OIDC/SSO: P1)

## Context

Two separate authentication planes exist: merchants calling `PaymentService` to create/confirm/capture/refund payments, and operators managing channels/routing rules/merchants/other operators through the console or API directly. ai-gateway's D04 solved this with three principal kinds collapsing into one `Principal` shape; this project follows the same shape, minus the OIDC branch (not implemented in this initial version).

## Decision

**Hierarchy**: Merchant → Store → API Key (`sk-pay-*`), mirroring ai-gateway's Tenant → Project → Virtual Key (`internal/biz/merchant.go`). A store's `country` overrides the merchant's `default_country` for region/cross-border determination (`MerchantUseCase.StoreCountry`).

**Merchant-plane auth**: `PaymentPlaneAuth` (`internal/middleware/payment_plane_auth.go`) accepts *either* a merchant API key *or* a management-plane credential (bootstrap admin token / admin key) on every `PaymentService` call. This exists so the console can list/read transactions for oversight without holding a merchant's own secret key — but the actual authorization boundary stays where it belongs: every mutation handler (`CreatePaymentIntent`/`Confirm`/`Capture`/`Cancel`/`RefundPayment`) resolves `merchantID` via `middleware.APIKeyFromCtx`, which an admin-only principal never populates. An admin-token caller can therefore read transactions but cannot move money through this plane — only a real API key can. (This split was a bug found and fixed during this build: `PaymentService` originally accepted only API keys, so the console's own Dashboard/Transactions pages 401'd against the admin token.)

**Management-plane auth**: `AdminAuth` (`internal/middleware/admin_auth.go`) resolves the bootstrap `admin_token` or an admin API key (`pk-adm-*`) to a `Principal` (`internal/biz/auth.go`). Both selectors are wired per-operation via Kratos's `middleware/selector`, matched against the generated `Operation` string (e.g. `/payment.v1.PaymentService/CreatePaymentIntent`) — not a blanket server-wide middleware, so the two auth schemes coexist on one HTTP/gRPC listener.

**RBAC**: four ranked roles (`biz.RoleViewer < Member < Admin < Owner`), scoped per-merchant via `PayAdminUserMerchantRole`; a platform admin is always Owner everywhere. Enforcement is currently declarative only (`Principal.HasRole`) — no handler actually calls it yet, matching ai-gateway's own documented gap at the same stage ("list/read endpoints open to any authenticated principal").

## Consequences

- OIDC/SSO session login (ai-gateway's third principal kind) is not implemented — `AuthService` has no `Login`/`Callback` RPCs. `GetCurrentPrincipal` exists for console introspection once a caller already has *a* credential (bootstrap token or admin key), but there's no browser login flow beyond pasting the token.
- RBAC role checks exist as a library (`Principal.HasRole`) but aren't called from any service handler yet — every authenticated principal (of either plane) can currently list/read across every merchant. Tracked as a P1 item.
