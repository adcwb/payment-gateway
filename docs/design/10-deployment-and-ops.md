# D10 · Deployment & Operations

> [中文版](../zh-CN/design/10-deployment-and-ops.md) · Part of the [payment-gateway documentation suite](../README.md) · Phase: P0

## Context

Same deployment shape as ai-gateway (single stateless Go binary + managed DB + Redis), with different port numbers so both projects can run side by side on one developer machine or one Kubernetes cluster without colliding.

## Decision

**Ports**: HTTP/REST + console `:8090`, gRPC `:9100`, Prometheus metrics `:9091` (ai-gateway uses `:8080`/`:9090`) — set in `backend/configs/config.yaml`, overridable via `PAYGW_HTTP_ADDR`/`PAYGW_GRPC_ADDR`/`PAYGW_METRICS_ADDR`.

**Multi-DB**: identical `openDialector` pattern to ai-gateway's `internal/data/data.go` — `mysql` (default in production), `postgres`, `sqlite` (`glebarez`, pure-Go, demo/tests only) selected by `database.driver`.

**Single binary**: `Dockerfile` is the same three-stage shape as ai-gateway's (Node builds the console → Go embeds it via `//go:embed all:dist` (`internal/console/console.go`) and cross-compiles statically → Alpine runtime), minus the homepage-embedding stage ai-gateway has and this project doesn't need.

**Compose stack** (`deploy/compose/docker-compose.yml`): `gateway` + `mysql` + `redis`, with an opt-in `--profile observability` adding `prometheus`+`grafana` — same pattern as ai-gateway's compose file, re-pointed at this project's ports/env-var names (`PAYGW_*`).

**Helm chart** (`deploy/helm/payment-gateway/`): stateless `Deployment` + `Service` + `Secret` (encryption key/admin token/DB DSN/Redis password) + optional `PodDisruptionBudget`/`ServiceMonitor` — same shape as ai-gateway's chart. `readinessProbe` hits `/readyz` (which actually pings the database, see [D08](08-observability.md)), `livenessProbe` hits `/healthz` (process-alive only).

**CI** (`.github/workflows/ci.yml`): `backend` (vet + race test + coverage gate + build), `backend-lint` (golangci-lint), `frontend` (tsc strict + vite build), `checkout-widget` (tsc + vite build), `docker` (image builds), `build-binary` (console→embed→binary artifact on every push to master), `postgres-smoke` (boots against real Postgres+Redis service containers, asserts `/readyz` and that the management plane rejects an unauthenticated call). No Playwright E2E job exists yet (see [D09](09-web-console-and-checkout-widget.md)'s Consequences).

**Release** (`.github/workflows/release.yml`): tag-triggered cross-compilation (linux/darwin × amd64/arm64 + windows/amd64) + `SHA256SUMS` + multi-arch GHCR image + GitHub Release with auto-generated notes — identical mechanism to ai-gateway's, module path and image name swapped.

## Consequences

- No Kubernetes operator exists (deferred by design, same call ai-gateway made) — the Helm chart assumes an externally-managed MySQL/PostgreSQL and Redis.
- The coverage gate is set conservatively low (20%, vs. ai-gateway's 11% at a comparable stage) reflecting this build's actual `internal/biz` test coverage (~26% including untested `channel`/`eventbus` subpackages) — a regression floor, not a target; the roadmap target is 60%, same as ai-gateway's.
