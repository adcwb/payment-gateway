# Grafana dashboards

No dashboard JSON ships yet. This version only exposes the default Prometheus
Go runtime/process metrics (`promhttp.Handler()`,
`backend/internal/server/http.go`) — no payment-specific business metrics
(success rate, channel latency, breaker state, cross-border volume by region)
are instrumented yet. Adding that instrumentation is a documented follow-up
(see `docs/design/06-observability.md`); a dashboard belongs here once it
exists.
