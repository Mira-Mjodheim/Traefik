package metrics

import (
	"sync"
	"sync/atomic"

	"github.com/aozorayama45/Traefik/pkg/server/router"
	"github.com/prometheus/client_golang/prometheus"
)

// Configuration holds the metrics configuration data.
type Configuration struct {
	CardinalityControlEnabled bool
	LabelFilter               map[string]bool
}

// Metrics is the main metrics struct.
type Metrics struct {
	currentConfiguration atomic.Value // holds *Configuration
	routerManager        *router.Manager
	mu                   sync.Mutex
	pool                 sync.Pool
}

// NewMetrics creates and initializes a new Metrics.
func NewMetrics(routerManager *router.Manager) *Metrics {
	m := &Metrics{
		routerManager: routerManager,
		pool: sync.Pool{
			New: func() interface{} {
				return make(map[string]string)
			},
		},
	}
	m.currentConfiguration.Store(&Configuration{})
	return m
}

// GetLabelMap returns a label map from the pool.
func (m *Metrics) GetLabelMap() map[string]string {
	return m.pool.Get().(map[string]string)
}

// PutLabelMap returns a label map to the pool.
func (m *Metrics) PutLabelMap(labelMap map[string]string) {
	for k := range labelMap {
		delete(labelMap, k)
	}
	m.pool.Put(labelMap)
}

// Update updates the metrics configuration.
func (m *Metrics) Update(newConfig *Configuration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Store the new configuration
	m.currentConfiguration.Store(newConfig)

	// Update the router manager with the new configuration
	m.routerManager.Update(newConfig.LabelFilter, m.currentConfiguration.Load().(*Configuration).CardinalityControlEnabled)
}

// GetMetrics returns the metrics for a given request.
func (m *Metrics) GetMetrics(req *http.Request) *prometheus.Registry {
	// Get the current configuration
	config := m.currentConfiguration.Load().(*Configuration)

	// Create a new label map
	labelMap := m.GetLabelMap()

	// Add labels to the label map
	labelMap["method"] = req.Method
	labelMap["path"] = req.URL.Path

	// Apply cardinality control
	if config.CardinalityControlEnabled {
		// Use a path template matching to prevent dynamic path segments
		pathTemplate := router.GetPathTemplate(req.URL.Path)
		labelMap["path_template"] = pathTemplate
		delete(labelMap, "path")
	}

	// Filter labels
	for k, v := range labelMap {
		if !config.LabelFilter[k] {
			delete(labelMap, k)
		}
	}

	// Create a new registry
	registry := prometheus.NewRegistry()

	// Register metrics
	registry.MustRegister(NewRequestDurationHistogramVec(labelMap))
	registry.MustRegister(NewRequestSizeHistogramVec(labelMap))
	registry.MustRegister(NewResponseSizeHistogramVec(labelMap))

	// Put the label map back to the pool
	m.PutLabelMap(labelMap)

	return registry
}
