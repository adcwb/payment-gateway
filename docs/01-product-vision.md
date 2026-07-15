# 01 · Product Vision

> [中文版](zh-CN/01-product-vision.md) · Part of the [payment-gateway documentation suite](README.md)

## One-sentence positioning

**payment-gateway is a self-hosted payment orchestration layer: a single Go binary that puts one API, region- and cross-border-aware routing, a double-entry ledger, and a normalized event bus between your applications and every payment channel you accept — cards, wallets, and crypto alike.**

The word *orchestration* is deliberate. This project does not become a card acquirer or hold a money-transmitter license — it never touches a raw card number, and it never custodies crypto. What it owns is everything around the actual charge: which channel handles a given region/method/cross-border combination, what happens when that channel fails, what got captured versus refunded, and a compliance-grade record of all of it.

## Why this project exists

Any team accepting payment from more than one source hits the same wall in the same order:

1. **Week 1** — integrate one PSP's SDK directly (say, Stripe). It works for domestic cards.
2. **Month 1** — a customer in China wants Alipay, a customer in the EU wants a local wallet, and a foreign-issued card starts drawing punitive cross-border fees through a domestic-only acquirer. Each new payment method means another SDK, another webhook format, another reconciliation script.
3. **Month 3** — finance asks why chargebacks differ by channel, engineering is maintaining five incompatible webhook handlers, and nobody can answer "how much did we settle last month, by currency" without exporting five dashboards.

Every team accepting payment from more than a handful of sources ends up building an internal orchestration layer. payment-gateway is that layer, built once, in the open, deliberately mirroring the same multi-provider-routing architecture the sibling [ai-gateway](https://github.com/adcwb/ai-gateway) project uses for LLM providers.

## Target users

### 1. The merchant integrating a checkout

A single team wiring up a checkout flow that needs to accept cards (Visa/Mastercard/Amex/UnionPay), Apple Pay/Google Pay, regional wallets (Alipay/WeChat Pay/PayPal), and possibly crypto — through one API, one webhook format, one ledger — instead of five SDKs.

### 2. The platform team routing multi-region payments

A team operating in multiple regions where the right payment method genuinely differs by customer geography (a CN customer defaults to Alipay/WeChat/UnionPay; a US customer defaults to card/PayPal/Apple Pay/Google Pay) and where cross-border transactions need to route to a channel that actually holds the settlement/FX licenses for it, rather than being force-fit through a domestic-only acquirer.

### 3. A platform like ai-gateway needing balance top-up

A self-hosted control plane that itself needs to accept payment for prepaid balance recharge, without building its own PSP integration — see [D11 · ai-gateway Integration](design/11-ai-gateway-integration.md).

## Design principles

1. **Orchestration, not acquiring.** The gateway is a routing/ledger/webhook layer over existing PSPs and processors. It never receives, stores, or logs a raw PAN/CVV — card data is tokenized client-side by the underlying channel's own SDK. This keeps a correctly-configured deployment at PCI **SAQ-A**, not the merchant-of-record burden of a real acquirer.
2. **Capability-based routing, not hardcoded channel logic.** A `ChannelAdapter` declares what it supports (methods, regions, currencies, cross-border, issuing regions); the router filters and fails over against those declarations. Adding a channel never touches routing code.
3. **The channel owns the FX rate.** Cross-border settlement amount/currency is whatever the channel reports — this gateway never quotes its own exchange rate or carries FX risk.
4. **No breaking changes to the payment lifecycle contract** once merchants integrate against it — `POST /v1/payment-intents` → confirm → capture → refund is a public contract, same invariant as ai-gateway's `/ai/v1/*`.
5. **Additive migrations, fail-open on economics / fail-closed on security** — same operating principles as ai-gateway, since a down Redis should degrade routing speed, not availability, while a bad credential must always reject.
