# Changelog

All notable changes to this project are documented in this file.

## [Unreleased]

### Added

- Initial payment orchestration gateway: merchants/API keys/RBAC, payment channel registry with capability-based routing (region × method × cross-border), payment lifecycle state machine with double-entry ledger, Stripe channel adapter (card, Apple Pay, Google Pay), mock adapters for Alipay/WeChat Pay/PayPal/UnionPay/crypto/cross-border specialist channels, inbound webhook verification + outbound merchant event bus, proto-first gRPC + HTTP API, merchant console, embeddable checkout widget.
