package middlewaregraphql

import (
	"context"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
)

type contextKey string

// DataloaderInitializer defines the interface for dataloader initialization
type DataloaderInitializer interface {
	// AttachDataloader initializes a dataloader and stores it in the context
	AttachDataloader(ctx context.Context) context.Context
}

type DataloaderMiddleware interface {
	Register(initializer DataloaderInitializer)
	GetMiddleware() func(srv *handler.Server) http.Handler
}

type DataloaderMiddlewareModule struct {
	initializers []DataloaderInitializer
}

type DataloaderMiddlewareModuleOpts struct {
}

func NewDataloaderMiddleware(opts DataloaderMiddlewareModuleOpts) DataloaderMiddleware {
	return &DataloaderMiddlewareModule{
		initializers: make([]DataloaderInitializer, 0),
	}
}

// Register adds a dataloader initializer to the registry
func (m *DataloaderMiddlewareModule) Register(initializer DataloaderInitializer) {
	m.initializers = append(m.initializers, initializer)
}

// GetMiddleware creates a middleware that initializes all registered dataloaders
func (m *DataloaderMiddlewareModule) GetMiddleware() func(srv *handler.Server) http.Handler {
	return func(srv *handler.Server) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Start with the original context
			ctx := r.Context()

			// Initialize each dataloader and update the context
			for _, initializer := range m.initializers {
				ctx = initializer.AttachDataloader(ctx)
			}

			// Continue with the updated context
			srv.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
