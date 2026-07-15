# Security Policy

## Supported versions

Security fixes are applied to the latest release line. Older tags do not receive backports until the project reaches v1.0.

## Reporting a vulnerability

Please **do not open a public GitHub issue** for security problems.

Report privately via **GitHub Security Advisories** ("Report a vulnerability" on the repository's Security tab). Include reproduction steps, affected configuration (database driver, deployment mode, channel adapters in use), and impact assessment if possible.

You can expect an acknowledgement within 72 hours and a status update within 14 days.

## PCI / compliance scope statement

payment-gateway is a **payment orchestration layer**, not a card acquirer or PSP. It never receives, stores, transmits, or logs raw card numbers (PAN) or CVV — card data is tokenized client-side by the underlying processor's own SDK (e.g. Stripe Elements / Adyen Web Components) before it ever reaches this service. This keeps a correctly-configured deployment's own PCI-DSS burden at **SAQ-A**. PCI-DSS compliance for the actual cardholder-data environment is the responsibility of each configured Payment Channel (Stripe, Adyen, etc.), not this project.

If you find a code path where PAN, CVV, or full track data would be accepted, logged, or persisted by this service, treat it as a critical security vulnerability and report it privately per the process above.

## Scope notes for deployers

- The management API is only protected when `system.admin_token` / `PAYGW_ADMIN_TOKEN` is set — an empty token logs a startup warning and leaves `/pay/gateway/*` open. Never expose an unconfigured instance to an untrusted network.
- `system.encryption_key` must be exactly 32 bytes and treated as a production secret: it encrypts channel credentials (PSP API keys/secrets) at rest.
- The metrics listener (`:9091`) is unauthenticated by design; bind it to an internal interface.
- Audit log bodies must never contain PAN/CVV — only channel tokens, card brand, last-4, and issuing country are permitted fields. Control database access accordingly regardless.
- Webhook endpoints verify each channel's signature (`VerifyWebhook`) before processing; do not disable signature verification in production.
