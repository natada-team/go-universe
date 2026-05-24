package retryable

import (
	"fmt"
	"time"
)

func Retry(fn func() error, maxRetries int, delay *time.Duration) error {
	var err error
	for i := 0; i <= maxRetries; i++ {
		err = fn()
		if err == nil {
			return nil // sukses
		}

		// Jika ini bukan percobaan terakhir, tunggu sebelum retry
		if i < maxRetries {
			fmt.Printf("Attempt %d failed: %v. Retrying in %v...\n", i+1, err, delay)
			if delay != nil {
				time.Sleep(*delay)
			}
		}
	}
	return fmt.Errorf("failed after %d attempts: %w", maxRetries+1, err)
}

func RetryWithBackoff(fn func() error, maxRetries int, initialDelay time.Duration) error {
	delay := initialDelay
	var err error
	for i := 0; i <= maxRetries; i++ {
		err = fn()
		if err == nil {
			return nil
		}
		if i < maxRetries {
			fmt.Printf("Failed (attempt %d). Retrying in %v...\n", i+1, delay)
			time.Sleep(delay)
			delay *= 2 // exponential backoff
		}
	}
	return fmt.Errorf("failed after %d attempts: %w", maxRetries+1, err)
}

func RetryIf(fn func() error, shouldRetry func(error) bool, maxRetries int, delay time.Duration) error {
	var err error
	for i := 0; i <= maxRetries; i++ {
		err = fn()
		if err == nil {
			return nil
		}
		if i < maxRetries && shouldRetry(err) {
			time.Sleep(delay)
			continue
		}
		break
	}
	return err
}
