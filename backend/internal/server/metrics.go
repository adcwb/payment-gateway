package server

import (
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/adcwb/payment-gateway/internal/conf"
)

// MetricsServer wraps *khttp.Server in a distinct type so Wire can
// disambiguate it from the main API/console *khttp.Server that
// NewHTTPServer also produces — two providers of the exact same concrete
// type would otherwise be an ambiguous binding.
type MetricsServer struct {
	*khttp.Server
}

// NewMetricsServer runs Prometheus /metrics on its own listener, separate
// from the REST API/console/webhook listener — mirrors ai-gateway's
// dedicated metrics port (docs/design/08-observability.md): the metrics
// endpoint is intentionally unauthenticated, so it must be reachable only
// from an internal network, not exposed on the same port as the public API.
func NewMetricsServer(c *conf.Bootstrap) *MetricsServer {
	var opts []khttp.ServerOption
	if c.Server.Metrics.Addr != "" {
		opts = append(opts, khttp.Address(c.Server.Metrics.Addr))
	}
	srv := khttp.NewServer(opts...)
	srv.HandlePrefix("/metrics", promhttp.Handler())
	return &MetricsServer{Server: srv}
}
