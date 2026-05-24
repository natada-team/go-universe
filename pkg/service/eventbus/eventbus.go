package eventbus

import (
	"context"
	"errors"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

var (
	ErrHandlerAlreadyRegistered = errors.New("handler ID already registered")
)

type Handler[T any] func(ctx context.Context, event T) error

type EventBus[T any] interface {
	Register(id string, handler Handler[T], opts ...RegisterOption) error
	Dispatch(ctx context.Context, event T, opts ...DispatchOption) error
}

type EventBusModule[T any] struct {
	handlers map[string]Handler[T]
	tracer   trace.Tracer
	name     string // For OTEL span naming
}

// Config for NewEventBus
// Use builder pattern for options
type Config struct {
	Name   string        // Name of the event bus for tracing
	Tracer trace.Tracer // Optional custom tracer
}

type Option func(*Config)

func WithName(name string) Option {
	return func(c *Config) {
		c.Name = name
	}
}

func WithTracer(tracer trace.Tracer) Option {
	return func(c *Config) {
		c.Tracer = tracer
	}
}

func NewEventBus[T any](opts ...Option) EventBus[T] {
	cfg := &Config{}
	for _, opt := range opts {
		opt(cfg)
	}
	tracer := cfg.Tracer
	if tracer == nil {
		tracer = otel.Tracer(cfg.Name)
	}
	eb := &EventBusModule[T]{
		handlers: make(map[string]Handler[T]),
		tracer:   tracer,
		name:     cfg.Name,
	}
	return eb
}

// RegisterConfig for Register
type RegisterConfig struct {
	// Add options like priority if needed
}

type RegisterOption func(*RegisterConfig)

// Example option: none for now, can extend

func (eb *EventBusModule[T]) Register(id string, handler Handler[T], opts ...RegisterOption) error {
	cfg := &RegisterConfig{}
	for _, opt := range opts {
		opt(cfg)
	}
	if _, exists := eb.handlers[id]; exists {
		return ErrHandlerAlreadyRegistered
	}
	eb.handlers[id] = handler
	return nil
}

type DispatchConfig struct {
}

type DispatchOption func(*DispatchConfig)

func (eb *EventBusModule[T]) Dispatch(ctx context.Context, event T, opts ...DispatchOption) error {
	cfg := &DispatchConfig{}
	for _, opt := range opts {
		opt(cfg)
	}
	handlers := make([]Handler[T], 0, len(eb.handlers))
	for _, h := range eb.handlers {
		handlers = append(handlers, h)
	}
	for _, handler := range handlers {
		spanCtx, span := eb.tracer.Start(ctx, fmt.Sprintf("%s.Dispatch", eb.name), trace.WithAttributes(attribute.String("event_type", fmt.Sprintf("%T", event))))
		err := handler(spanCtx, event)
		span.End()
		if err != nil {
			return err
		}
	}
	return nil
}

// EventBus is inheritable via embedding, e.g.:
// type MyEventBus struct { EventBus[MyEvent] }
// func NewMyEventBus() *MyEventBus { return &MyEventBus{NewEventBus[MyEvent]()} }
