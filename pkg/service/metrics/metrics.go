package metrics

import (
	"fmt"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// MetricsService defines the interface for metrics collection
type MetricsService interface {
	// GraphQL metrics
	RecordGraphQLRequest(operation string, duration time.Duration, success bool)
	RecordGraphQLError(operation string, errorType string)

	// HTTP metrics
	RecordHTTPRequest(method string, path string, status int, duration time.Duration)

	// Database metrics
	RecordDatabaseQuery(operation string, table string, duration time.Duration, success bool)

	// Custom business metrics
	IncrementCounter(name string, labels map[string]string)
	RecordHistogram(name string, value float64, labels map[string]string)
}

type MetricsServiceModule struct {
	// GraphQL metrics
	graphqlRequestsTotal   *prometheus.CounterVec
	graphqlRequestDuration *prometheus.HistogramVec
	graphqlErrorsTotal     *prometheus.CounterVec

	// HTTP metrics
	httpRequestsTotal   *prometheus.CounterVec
	httpRequestDuration *prometheus.HistogramVec

	// Database metrics
	dbQueriesTotal  *prometheus.CounterVec
	dbQueryDuration *prometheus.HistogramVec

	// System metrics
	activeConnections prometheus.Gauge

	// Custom metrics registry
	customCounters   map[string]*prometheus.CounterVec
	customHistograms map[string]*prometheus.HistogramVec

	namespace string
}

type MetricsServiceOpts struct {
	ServiceName string
	Namespace   string
}

func NewMetricsService(opts MetricsServiceOpts) MetricsService {
	namespace := opts.Namespace

	service := &MetricsServiceModule{
		customCounters:   make(map[string]*prometheus.CounterVec),
		customHistograms: make(map[string]*prometheus.HistogramVec),
		namespace:        namespace,
	}

	// Initialize GraphQL metrics
	service.graphqlRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: "graphql",
			Name:      "requests_total",
			Help:      "Total number of GraphQL requests",
		},
		[]string{"operation", "operation_type", "success"},
	)

	service.graphqlRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Subsystem: "graphql",
			Name:      "request_duration_seconds",
			Help:      "GraphQL request duration in seconds",
			Buckets:   prometheus.DefBuckets,
		},
		[]string{"operation", "operation_type"},
	)

	service.graphqlErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: "graphql",
			Name:      "errors_total",
			Help:      "Total number of GraphQL errors",
		},
		[]string{"operation", "error_type"},
	)

	// Initialize HTTP metrics
	service.httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: "http",
			Name:      "requests_total",
			Help:      "Total number of HTTP requests",
		},
		[]string{"method", "path", "status_code"},
	)

	service.httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Subsystem: "http",
			Name:      "request_duration_seconds",
			Help:      "HTTP request duration in seconds",
			Buckets:   prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	// Initialize Database metrics
	service.dbQueriesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: "database",
			Name:      "queries_total",
			Help:      "Total number of database queries",
		},
		[]string{"operation", "table", "success"},
	)

	service.dbQueryDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Subsystem: "database",
			Name:      "query_duration_seconds",
			Help:      "Database query duration in seconds",
			Buckets:   []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10},
		},
		[]string{"operation", "table"},
	)

	// Initialize system metrics
	service.activeConnections = promauto.NewGauge(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Subsystem: "system",
			Name:      "active_connections",
			Help:      "Number of active connections",
		},
	)

	return service
}

// GraphQL metrics implementation
func (m *MetricsServiceModule) RecordGraphQLRequest(operation string, duration time.Duration, success bool) {
	operationType := m.getOperationType(operation)
	successStr := "false"
	if success {
		successStr = "true"
	}

	m.graphqlRequestsTotal.WithLabelValues(operation, operationType, successStr).Inc()
	m.graphqlRequestDuration.WithLabelValues(operation, operationType).Observe(duration.Seconds())
}

func (m *MetricsServiceModule) RecordGraphQLError(operation string, errorType string) {
	m.graphqlErrorsTotal.WithLabelValues(operation, errorType).Inc()
}

// HTTP metrics implementation
func (m *MetricsServiceModule) RecordHTTPRequest(method string, path string, status int, duration time.Duration) {
	statusStr := fmt.Sprintf("%d", status)

	m.httpRequestsTotal.WithLabelValues(method, path, statusStr).Inc()
	m.httpRequestDuration.WithLabelValues(method, path).Observe(duration.Seconds())
}

// Database metrics implementation
func (m *MetricsServiceModule) RecordDatabaseQuery(operation string, table string, duration time.Duration, success bool) {
	successStr := "false"
	if success {
		successStr = "true"
	}

	m.dbQueriesTotal.WithLabelValues(operation, table, successStr).Inc()
	m.dbQueryDuration.WithLabelValues(operation, table).Observe(duration.Seconds())
}

// Custom metrics implementation
func (m *MetricsServiceModule) IncrementCounter(name string, labels map[string]string) {
	counter, exists := m.customCounters[name]
	if !exists {
		labelNames := make([]string, 0, len(labels))
		for k := range labels {
			labelNames = append(labelNames, k)
		}

		counter = promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: m.namespace,
				Subsystem: "custom",
				Name:      name,
				Help:      "Custom counter metric: " + name,
			},
			labelNames,
		)
		m.customCounters[name] = counter
	}

	labelValues := make([]string, 0, len(labels))
	for _, v := range labels {
		labelValues = append(labelValues, v)
	}

	counter.WithLabelValues(labelValues...).Inc()
}

func (m *MetricsServiceModule) RecordHistogram(name string, value float64, labels map[string]string) {
	histogram, exists := m.customHistograms[name]
	if !exists {
		labelNames := make([]string, 0, len(labels))
		for k := range labels {
			labelNames = append(labelNames, k)
		}

		histogram = promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: m.namespace,
				Subsystem: "custom",
				Name:      name,
				Help:      "Custom histogram metric: " + name,
				Buckets:   prometheus.DefBuckets,
			},
			labelNames,
		)
		m.customHistograms[name] = histogram
	}

	labelValues := make([]string, 0, len(labels))
	for _, v := range labels {
		labelValues = append(labelValues, v)
	}

	histogram.WithLabelValues(labelValues...).Observe(value)
}

// Helper function to determine GraphQL operation type
func (m *MetricsServiceModule) getOperationType(operation string) string {
	// Simple heuristic - you might want to make this more sophisticated
	if len(operation) == 0 {
		return "unknown"
	}

	// Common GraphQL operation prefixes
	switch operation[0] {
	case '{':
		return "query"
	default:
		if len(operation) > 8 && operation[:8] == "mutation" {
			return "mutation"
		} else if len(operation) > 12 && operation[:12] == "subscription" {
			return "subscription"
		}
		return "query"
	}
}
