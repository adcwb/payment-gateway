# D08 · Observability

> [中文版](../zh-CN/design/08-observability.md) · Part of the [payment-gateway documentation suite](../README.md) · Phase: P1 (present state is P0 baseline)

## Context

ai-gateway's D05 built a full custom Prometheus instrument set (cardinality rules, per-request-path spans, OTel tracing) over several iterations. This initial payment-gateway build ships the baseline that predates all of that — worth documenting honestly rather than implying more exists than does.

## Decision (current state)

**Metrics**: `internal/server/http.go` mounts `promhttp.Handler()` on `/metrics` — the default Prometheus client_golang Go runtime/process collectors (goroutines, GC, memory) only. No payment-specific business metrics (authorization success rate, channel latency, breaker-open events, cross-border volume by region) are instrumented anywhere in `internal/biz`.

**Health/readiness**: `GET /healthz` is a static liveness check (process is up). `GET /readyz` (`internal/server/http.go`) actually pings the database (`sqlDB.PingContext`) and returns 503 if unreachable — a real readiness check, not a duplicate of `/healthz`, added specifically so a Kubernetes rolling deployment (see [D10](10-deployment-and-ops.md)'s Helm chart) doesn't route traffic to a pod that can't reach its database.

**Tracing**: none. No OTel integration exists in this version.

## Consequences

- `deploy/grafana/dashboards/` ships empty (with a README explaining why) rather than a fabricated dashboard JSON referencing metrics that don't exist — a dashboard belongs there once real instrumentation lands, not before.
- Debugging a routing/breaker decision in production today means reading logs (`log.Helper` warnings on breaker transitions, `internal/biz/router.go`) rather than querying a metric or trace — acceptable for an initial deployment, a real gap at any meaningful transaction volume.
- Recommended P1 instrumentation, mirroring ai-gateway's D05 cardinality rule (never label by per-transaction ID): `payment_authorize_total{channel,method_type,status}`, `payment_authorize_latency_seconds{channel}`, `channel_breaker_state{channel}`, `cross_border_payment_total{region,channel}`.
