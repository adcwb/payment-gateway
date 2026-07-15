# payment-gateway Documentation

> 中文版文档见 [docs/zh-CN/](zh-CN/README.md) · Chinese documentation lives in [docs/zh-CN/](zh-CN/README.md)

**payment-gateway** is a self-hosted payment orchestration layer written in Go. It sits in front of your payment processors — Stripe, Alipay, WeChat Pay, PayPal, UnionPay, cross-border specialists, and crypto processors — giving you one API for card/wallet/crypto payments, region- and cross-border-aware routing with failover, a double-entry ledger, and a normalized webhook/event bus, from a single binary.

This directory contains the product planning and technical design suite that guides the project.

## How to read these documents

Start with the three top-level documents, in order. They establish what the product is, where it stands today, and how it gets to where it is going. The design documents under [design/](design/) are self-contained deep dives — read the ones relevant to the capability you care about.

### Top-level documents

| Document | What it covers |
| -------- | -------------- |
| [01 · Product Vision](01-product-vision.md) | Positioning, target users, design principles |
| [02 · Gap Analysis](02-gap-analysis.md) | Honest inventory of current capabilities and what is missing, grounded in the actual codebase |
| [03 · Roadmap](03-roadmap.md) | Phased delivery plan (P0–P2) with exit criteria for each phase |

### Design documents

| Document | Phase | What it covers |
| -------- | ----- | -------------- |
| [D01 · Channel Adapters & Routing](design/01-channel-adapters-and-routing.md) | P0 | `ChannelAdapter` interface, capability bits, region/method/cross-border routing, failover/circuit breaking |
| [D02 · Payment Lifecycle & Ledger](design/02-payment-lifecycle-and-ledger.md) | P0 | State machine, idempotency, double-entry ledger, reconciliation |
| [D03 · Multi-Tenancy & Auth](design/03-multi-tenancy-and-auth.md) | P0 | Merchant/store/API key hierarchy, RBAC, admin auth |
| [D04 · Security & PCI Scope](design/04-security-and-pci-scope.md) | P0 | Tokenization boundary, encryption at rest, sensitive-field redaction, SAQ-A posture |
| [D05 · Webhooks & Event Bus](design/05-webhooks-and-eventbus.md) | P0 | Inbound PSP webhook verification, outbound merchant event bus |
| [D06 · Wallet Tokens (Apple Pay / Google Pay)](design/06-wallet-tokens-apple-google-pay.md) | P0 | Domain verification, merchant validation, device capability detection |
| [D07 · Cross-Border Payments & FX](design/07-cross-border-payments-and-fx.md) | P0 | Cross-border determination, BIN lookup fallback, capability-based channel filtering, multi-currency ledger |
| [D08 · Observability](design/08-observability.md) | P1 | Metrics, health/readiness endpoints, current gaps |
| [D09 · Web Console & Checkout Widget](design/09-web-console-and-checkout-widget.md) | P0 | Merchant console pages, embeddable checkout widget |
| [D10 · Deployment & Operations](design/10-deployment-and-ops.md) | P0 | Compose/Helm, multi-database support, CI/release |
| [D11 · ai-gateway Integration](design/11-ai-gateway-integration.md) | P1 | How ai-gateway integrates as a client for balance top-up |

## Document conventions

- **English is authoritative.** The Chinese mirror under [zh-CN/](zh-CN/README.md) is kept structurally parallel; when the two disagree, the English version wins.
- **Designs reference real code.** When a design describes a decision, it cites the actual file and function, verified against the repository at the time of writing.
- **ADR-style decisions.** Significant choices are recorded as *Context → Decision → Consequences* so future contributors understand not just *what* was chosen but *why*.
- **Phases, not dates.** The roadmap is organized around capability phases (P0–P2) with exit criteria, not calendar promises.

## Contributing to these documents

Design documents are living artifacts. If an implementation diverges from a design, update the design in the same pull request. Substantial changes to a decision should append a new ADR entry rather than silently rewriting the old one.
