# D09 · Web Console & Checkout Widget

> [中文版](../zh-CN/design/09-web-console-and-checkout-widget.md) · Part of the [payment-gateway documentation suite](../README.md) · Phase: P0

## Context

Two distinct frontends serve two distinct audiences: an **operator/merchant console** (configure channels, routing rules, view transactions — internal users, authenticated) and a **customer-facing checkout widget** (a shopper picking a payment method on a merchant's own site — external users, must never hold a merchant secret). ai-gateway only needed the first kind; this project's payment domain requires both.

## Decision

**Console** (`frontend/`): same architecture as ai-gateway's console — Vite + React 18 + TypeScript strict, hand-rolled design system (`src/styles.css` + `src/components/ui.tsx`, no UI framework), `src/api/client.ts`'s `useAsync` hook pattern, `src/i18n.ts` bilingual dictionary. Deliberately a different visual identity ("Ledger": cool slate/navy, signal-blue accent, monospace for money/IDs) — same architectural DNA, not a reskin. One structural difference from ai-gateway's `{code,data,msg}` envelope: this backend's HTTP surface is proto-generated (`protoc-gen-go-http`), so a successful call returns the response message's JSON directly and a failed call returns Kratos's default `{code,reason,message}` shape — `api/client.ts`'s `request()` is adapted accordingly.

Pages: Dashboard, Merchants (+ nested Stores panel), API Keys, Payment Channels, Routing Rules, Transactions (+ refund action from a detail modal), Users & Admin Keys.

**Checkout widget** (`checkout-widget/`): an independent, framework-agnostic TypeScript package (not part of the console's React tree) built as a UMD+ESM library (`vite.config.ts`'s `build.lib`) — a merchant drops in `<script src="checkout-widget.js">` on their own site. `PaymentGatewayCheckout.eligibleMethods()` calls `GET /v1/checkout/methods`, then narrows Apple Pay/Google Pay by client-side device-capability probes (see [D06](06-wallet-tokens-apple-google-pay.md)) before `mount()` renders one button per eligible method. The widget explicitly does not collect card data — `onMethodSelected` hands control back to the host page to invoke that channel's own client-side SDK, keeping raw PAN entry out of any code this project ships (see [D04](04-security-and-pci-scope.md)).

## Consequences

- **Known gap, called out in both the widget's own README and [02-gap-analysis.md](../02-gap-analysis.md)**: `GET /v1/checkout/methods` currently authenticates with the same merchant secret key (`sk-pay-*`) every other `PaymentService` call uses. That key must never be embedded in browser-shipped code — until a publishable-key scheme exists, a real integration must proxy this call through the merchant's own backend, not set `authToken` directly in a client bundle. This is the single most important thing to fix before recommending the widget for a production checkout.
- The widget renders bare buttons, not a styled checkout UI — intentionally minimal (P0 scope), leaving presentation to the host page's own design system.
- No Playwright/E2E suite exists for the console yet (ai-gateway's `frontend/e2e/` pattern was not ported in this initial build) — verification so far has been manual (a live browser session against the real backend, see the build's own verification notes) plus `npm run build`'s `tsc --strict` gate.
