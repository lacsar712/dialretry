package retry

import (
	"context"
	"errors"
	"time"
)

// DialFunc attempts a connection.
type DialFunc func(ctx context.Context) error

// Do retries dial until success or attempts exhausted.
// It must return promptly when ctx is cancelled.
func Do(ctx context.Context, attempts int, backoff time.Duration, dial DialFunc) error {
	if attempts <= 0 {
		attempts = 1
	}
	var last error
	for i := 0; i < attempts; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		last = dial(ctx)
		if last == nil {
			return nil
		}
		if i+1 == attempts {
			break
		}
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	if last == nil {
		last = errors.New("dial failed")
	}
	return last
}
