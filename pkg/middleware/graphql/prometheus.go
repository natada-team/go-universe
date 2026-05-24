package middlewaregraphql

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/rs/zerolog/log"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"k3mart.tech/public/go-universe/pkg/service/metrics"
)

// PrometheusMiddleware defines interface for Prometheus GraphQL middleware
type PrometheusMiddleware interface {
	Apply(srv *handler.Server)
}

type PrometheusMiddlewareModule struct {
	metricsService metrics.MetricsService
	serviceName    string
}

type PrometheusMiddlewareOpts struct {
	MetricsService metrics.MetricsService
	ServiceName    string
}

func NewPrometheusMiddleware(opts PrometheusMiddlewareOpts) PrometheusMiddleware {
	serviceName := opts.ServiceName

	return &PrometheusMiddlewareModule{
		metricsService: opts.MetricsService,
		serviceName:    serviceName,
	}
}

func (m *PrometheusMiddlewareModule) Apply(srv *handler.Server) {
	// Add middleware for tracking request metrics
	srv.AroundOperations(m.operationMiddleware)
	srv.AroundResponses(m.responseMiddleware)
}

// operationMiddleware tracks GraphQL operations
func (m *PrometheusMiddlewareModule) operationMiddleware(ctx context.Context, next graphql.OperationHandler) graphql.ResponseHandler {
	start := time.Now()
	oc := graphql.GetOperationContext(ctx)

	// Extract operation info
	operationName := "unknown"
	operationType := "query"

	if oc.Operation != nil {
		if oc.Operation.Name != "" {
			operationName = oc.Operation.Name
		} else if len(oc.Operation.SelectionSet) > 0 {
			// If no operation name, use the first field name
			if field, ok := oc.Operation.SelectionSet[0].(*ast.Field); ok {
				operationName = field.Name
			}
		}

		operationType = string(oc.Operation.Operation)
	}

	// Store operation info in context for response middleware
	ctx = context.WithValue(ctx, "prometheus_operation_name", operationName)
	ctx = context.WithValue(ctx, "prometheus_operation_type", operationType)
	ctx = context.WithValue(ctx, "prometheus_start_time", start)

	return next(ctx)
}

// responseMiddleware tracks GraphQL responses and errors
func (m *PrometheusMiddlewareModule) responseMiddleware(ctx context.Context, next graphql.ResponseHandler) *graphql.Response {
	response := next(ctx)

	// Extract stored operation info
	operationName, _ := ctx.Value("prometheus_operation_name").(string)
	operationType, _ := ctx.Value("prometheus_operation_type").(string)
	startTime, _ := ctx.Value("prometheus_start_time").(time.Time)

	if operationName == "" {
		operationName = "unknown"
	}
	if operationType == "" {
		operationType = "query"
	}
	if startTime.IsZero() {
		startTime = time.Now()
	}

	duration := time.Since(startTime)
	hasErrors := len(response.Errors) > 0

	// Record GraphQL request metrics
	if m.metricsService != nil {
		m.metricsService.RecordGraphQLRequest(operationName, duration, !hasErrors)

		// Record errors if any
		if hasErrors {
			for _, err := range response.Errors {
				errorType := m.categorizeError(err)
				m.metricsService.RecordGraphQLError(operationName, errorType)
			}
		}
	}

	// Log metrics for debugging
	log.Debug().
		Str("operation", operationName).
		Str("type", operationType).
		Dur("duration", duration).
		Bool("success", !hasErrors).
		Int("error_count", len(response.Errors)).
		Msg("GraphQL operation completed")

	return response
}

// categorizeError categorizes GraphQL errors for better metrics
func (m *PrometheusMiddlewareModule) categorizeError(err *gqlerror.Error) string {
	if err == nil {
		return "unknown"
	}

	errorMessage := strings.ToLower(err.Message)

	// Categorize common error types
	switch {
	case strings.Contains(errorMessage, "validation"):
		return "validation_error"
	case strings.Contains(errorMessage, "syntax"):
		return "syntax_error"
	case strings.Contains(errorMessage, "unauthorized") || strings.Contains(errorMessage, "forbidden"):
		return "auth_error"
	case strings.Contains(errorMessage, "not found"):
		return "not_found_error"
	case strings.Contains(errorMessage, "database") || strings.Contains(errorMessage, "sql"):
		return "database_error"
	case strings.Contains(errorMessage, "timeout"):
		return "timeout_error"
	case strings.Contains(errorMessage, "rate limit"):
		return "rate_limit_error"
	default:
		return "internal_error"
	}
}

// HTTPMiddleware creates HTTP middleware for REST endpoints
func (m *PrometheusMiddlewareModule) HTTPMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Create a response writer wrapper to capture status code
			wrapper := &responseWriterWrapper{
				ResponseWriter: w,
				statusCode:     200, // default status
			}

			// Process request
			next.ServeHTTP(wrapper, r)

			// Record metrics
			duration := time.Since(start)
			if m.metricsService != nil {
				m.metricsService.RecordHTTPRequest(
					r.Method,
					r.URL.Path,
					wrapper.statusCode,
					duration,
				)
			}

			log.Debug().
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Int("status", wrapper.statusCode).
				Dur("duration", duration).
				Msg("HTTP request completed")
		})
	}
}

// responseWriterWrapper wraps http.ResponseWriter to capture status code
type responseWriterWrapper struct {
	http.ResponseWriter
	statusCode int
}

func (w *responseWriterWrapper) WriteHeader(statusCode int) {
	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *responseWriterWrapper) Write(data []byte) (int, error) {
	return w.ResponseWriter.Write(data)
}

// GetPrometheusOperationName extracts a clean operation name from GraphQL operation
func GetPrometheusOperationName(operation *ast.OperationDefinition) string {
	if operation == nil {
		return "unknown"
	}

	// Use operation name if available
	if operation.Name != "" {
		return operation.Name
	}

	// Otherwise, try to construct from selection set
	if len(operation.SelectionSet) == 0 {
		return "empty_operation"
	}

	var fieldNames []string
	for _, selection := range operation.SelectionSet {
		if field, ok := selection.(*ast.Field); ok {
			fieldNames = append(fieldNames, field.Name)
		}
	}

	if len(fieldNames) == 0 {
		return "unknown_fields"
	}

	if len(fieldNames) == 1 {
		return fieldNames[0]
	}

	// For multiple fields, create a combined name (but limit length)
	combined := strings.Join(fieldNames, "_")
	if len(combined) > 50 {
		return fmt.Sprintf("multi_field_operation_%d", len(fieldNames))
	}

	return combined
}
