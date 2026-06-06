package metrics

import (
	"net/http"
	"sync"

	"github.com/aozorayama45/Traefik/pkg/metrics"
	"github.com/aozorayama45/Traefik/pkg/server/router"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// MetricsMiddleware is a middleware that collects metrics for incoming requests.
type MetricsMiddleware struct {
	metrics *metrics.Metrics
	mu      sync.Mutex
	pool    sync.Pool
}

// NewMetricsMiddleware creates and initializes a new MetricsMiddleware.
func NewMetricsMiddleware(metrics *metrics.Metrics) *MetricsMiddleware {
	m := &MetricsMiddleware{
		metrics: metrics,
		pool: sync.Pool{
			New: func() interface{} {
				return &promhttp.Handler{}
			},
		},
	}
	return m
}

// GetHandler returns a handler for the metrics middleware.
func (m *MetricsMiddleware) GetHandler(req *http.Request) http.Handler {
	// Get the metrics for the request
	registry := m.metrics.GetMetrics(req)

	// Get a handler from the pool
	handler := m.pool.Get().(*promhttp.Handler)
	*handler = promhttp.HandlerFor(registry)

	// Serve the handler
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.ServeHTTP(w, r)
		m.pool.Put(handler)
	})
}
