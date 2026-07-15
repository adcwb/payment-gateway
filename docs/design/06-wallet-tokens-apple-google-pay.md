# D06 · Wallet Tokens (Apple Pay / Google Pay)

> [中文版](../zh-CN/design/06-wallet-tokens-apple-google-pay.md) · Part of the [payment-gateway documentation suite](../README.md) · Phase: P0

## Context

Apple Pay and Google Pay are not separate acquiring networks — a tokenized Apple Pay/Google Pay payment still settles over Visa/Mastercard/Amex/etc. Treating them as fully independent payment rails (separate adapters, separate credentials, separate routing) would be architecturally wrong and would duplicate the card-acquiring relationship for no reason. This document records how the gateway actually models them.

## Decision

**Method taxonomy**: `METHOD_TYPE_APPLE_PAY`/`METHOD_TYPE_GOOGLE_PAY` exist as distinct `MethodType` values (so routing rules and eligibility responses can still distinguish them for display/UX purposes), but the Stripe adapter's `Authorize` (`internal/biz/channel/stripe.go`) never branches on method type — it always speaks the PaymentIntents API with `payment_method_types: ["card"]`, because Apple Pay/Google Pay tokenization on Stripe's side already surfaces as a card `PaymentMethod` with `card.wallet.type == "apple_pay"|"google_pay"`. One code path handles all three.

**Domain verification**: Apple requires a static file at `/.well-known/apple-developer-merchantid-domain-association` proving domain ownership before Apple Pay JS will function on it. `internal/service/webhook.go`'s `AppleDomainAssociationHandler` serves this from an operator-configured local file path (`system.apple_pay_domain_association_file` / `PAYGW_APPLE_PAY_DOMAIN_ASSOCIATION_FILE`) — the file's *content* is issued by Apple per verified domain and isn't something this gateway generates.

**Merchant validation**: when the underlying channel is Stripe, Stripe.js's own Payment Request Button performs the entire `ApplePaySession` merchant-validation handshake against Stripe's servers internally — this gateway does **not** proxy that handshake itself (an earlier design draft assumed it would need to; corrected once Stripe's actual client SDK behavior was confirmed, see `checkout-widget/src/apple-pay.ts`'s comment). What the gateway doesn't yet automate is registering the checkout domain with Stripe's `ApplePayDomain` API — an operator must do this manually today.

**Device-capability detection**: `checkout-widget/src/apple-pay.ts` (`ApplePaySession.canMakePayments()`) and `google-pay.ts` (`google.payments.api.PaymentsClient.isReadyToPay`) run *client-side*, narrowing the server-reported eligible-methods list (which only knows region/channel configuration, not the browser) before rendering a button — a method the server allows but this specific browser/device can't actually present never renders a dead button.

## Consequences

- Domain registration with Stripe's `ApplePayDomain` API is manual (P1 automation candidate) — Apple Pay through Stripe will not actually work end-to-end until an operator does this once per domain, even though the file-serving half is automated.
- Because Apple/Google Pay ride the card adapter path, adding a *non-Stripe* channel that wants to support these wallets means that channel's own adapter must handle the same token-unification internally — there's no shared gateway-level wallet-token normalization layer beyond "the method type exists in the taxonomy."
