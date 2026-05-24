package eventbus
import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewEventBus(t *testing.T) {
	eb := NewEventBus[string]()
	assert.NotNil(t, eb)
	// Test that we can cast to the concrete type to access internal fields
	ebModule := eb.(*EventBusModule[string])
	assert.NotNil(t, ebModule.handlers)
	assert.NotNil(t, ebModule.tracer)
}

func TestRegister(t *testing.T) {
	eb := NewEventBus[string]()
	err := eb.Register("handler1", func(ctx context.Context, event string) error {
		return nil
	})
	assert.NoError(t, err)

	err = eb.Register("handler1", func(ctx context.Context, event string) error {
		return nil
	})
	assert.ErrorIs(t, err, ErrHandlerAlreadyRegistered)
}

func TestDispatch(t *testing.T) {
	eb := NewEventBus[string]()
	called := 0
	eb.Register("handler1", func(ctx context.Context, event string) error {
		called++
		assert.Equal(t, "test", event)
		return nil
	})
	eb.Register("handler2", func(ctx context.Context, event string) error {
		called++
		return nil
	})

	err := eb.Dispatch(context.Background(), "test")
	assert.NoError(t, err)
	assert.Equal(t, 2, called)
}

func TestDispatchWithError(t *testing.T) {
	eb := NewEventBus[string]()
	eb.Register("handler1", func(ctx context.Context, event string) error {
		return errors.New("error")
	})

	err := eb.Dispatch(context.Background(), "test")
	assert.Error(t, err)
}

type CustomEvent string

type CustomEventBus struct {
	EventBus[CustomEvent]
}

func NewCustomEventBus(opts ...Option) *CustomEventBus {
	return &CustomEventBus{NewEventBus[CustomEvent](opts...)}
}

func TestInheritance(t *testing.T) {
	eb := NewCustomEventBus()
	called := false
	err := eb.Register("handler1", func(ctx context.Context, event CustomEvent) error {
		called = true
		assert.Equal(t, CustomEvent("custom"), event)
		return nil
	})
	assert.NoError(t, err)

	err = eb.Dispatch(context.Background(), CustomEvent("custom"))
	assert.NoError(t, err)
	assert.True(t, called)
}