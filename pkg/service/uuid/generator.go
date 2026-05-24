package uuid

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"k3mart.tech/public/go-universe/pkg/service/retryable"
)

type UUIDGenerator interface {
	GenerateUUIDV7() (uuid.UUID, error)
}

type ServiceModule struct {
	maxAttempt int
	maxTimeout int
}

type ServiceOpts struct {
	MaxAttempt int
	MaxTimeout int
}

func NewUUIDGenerator(o *ServiceOpts) UUIDGenerator {
	return &ServiceModule{
		maxAttempt: o.MaxAttempt,
		maxTimeout: o.MaxTimeout,
	}
}

func (m *ServiceModule) GenerateUUIDV7() (resUUID uuid.UUID, err error) {
	attempt := 0

	maxAttempts := 3
	if m.maxAttempt == 0 {
		maxAttempts = m.maxAttempt
	}

	timeout := 1 * time.Second
	if m.maxTimeout == 0 {
		timeout = time.Duration(m.maxTimeout) * time.Second
	}

	err = retryable.Retry(func() error {
		attempt++

		resUUID, err = uuid.NewV7()
		if err != nil {
			if attempt == maxAttempts {
				return err
			}
		}
		return nil
	}, maxAttempts, &timeout)

	if err != nil {
		err = fmt.Errorf("failed to generate UUID: %w", err)
		return uuid.Nil, err
	}
	return resUUID, nil
}
