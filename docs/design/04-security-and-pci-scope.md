# D04 · Security & PCI Scope

> [中文版](../zh-CN/design/04-security-and-pci-scope.md) · Part of the [payment-gateway documentation suite](../README.md) · Phase: P0

## Context

The single most consequential product decision made for this project (see [01-product-vision.md](../01-product-vision.md)) is that payment-gateway is an **orchestration layer**, not a card acquirer: it never receives, stores, or transmits a raw card number (PAN) or CVV. This document records what enforces that boundary in code, not just in the pitch.

## Decision

**Tokenization boundary**: every `ChannelAdapter.Authorize` call takes a `PaymentMethodToken` (an opaque string) — never a card number. The token is produced by the channel's own client-side SDK (Stripe Elements / Stripe's Payment Request Button for card+Apple Pay+Google Pay) before this gateway's `ConfirmPaymentIntent` is ever called. `checkout-widget/` explicitly does not collect card data itself (see its README) — it renders method buttons and hands off to the channel's SDK.

**Encryption at rest**: channel credentials (`PayChannel.CredentialsEncrypted`) are AES-256-GCM encrypted via `internal/pkg/aes.go` — the exact same function ai-gateway uses for provider/virtual-key secrets — keyed by `system.encryption_key` (must be exactly 32 bytes, checked at startup in `cmd/server/main.go`). Merchant API keys and admin keys are never stored in reversible form at all — only their SHA-256 hash (`internal/biz/id.go`'s `newSecret`/`hashSecret`), the plaintext shown to the caller exactly once at creation.

**Sensitive-field redaction**: the data model has no field for PAN, CVV, or full track data anywhere — `PayPaymentIntent.PaymentMethodToken` is typed and documented as "the opaque channel-issued token ... never a raw PAN" (`internal/data/model/payment_intent.go`). Audit/ledger rows carry only channel references, card brand/network, last-4-equivalent metadata the channel supplies, and issuing country.

**Domain-scoped secrets**: webhook signature verification uses a per-channel secret (`credentials["webhook_secret"]` for Stripe), never a shared platform-wide secret — a compromised channel's webhook secret can't be used to forge events for a different channel.

## Consequences

- This gateway's own PCI posture, correctly configured, is SAQ-A — but that's a claim about *this code*, not a guarantee about every possible deployment. An operator who patches in a channel adapter that accepts raw card fields directly (rather than a tokenized SDK flow) would break the boundary this document describes; that would be a critical vulnerability, not a supported configuration (see [SECURITY.md](../../SECURITY.md)).
- The "channel supplies card metadata" assumption (used for cross-border determination, see [D07](07-cross-border-payments-and-fx.md)) means channels that *don't* report an issuing country degrade to the BIN-lookup fallback, which is intentionally coarse — see D07's Consequences.
