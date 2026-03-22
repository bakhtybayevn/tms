package interceptor

import (
	grpcprom "github.com/grpc-ecosystem/go-grpc-middleware/providers/prometheus"
	"github.com/prometheus/client_golang/prometheus"
)

// NewServerMetrics creates a gRPC Prometheus server metrics interceptor
// and registers it with the default Prometheus registry.
func NewServerMetrics() *grpcprom.ServerMetrics {
	metrics := grpcprom.NewServerMetrics(
		grpcprom.WithServerHandlingTimeHistogram(
			grpcprom.WithHistogramBuckets(prometheus.DefBuckets),
		),
	)
	prometheus.MustRegister(metrics)
	return metrics
}
