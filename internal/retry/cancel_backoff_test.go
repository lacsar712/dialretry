package retry_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/dialretry/internal/retry"
)

// TestDoCancelDuringBackoffReturnsPromptly reproduces the production issue:
// after the first dial fails and Do enters the inter-attempt wait, cancelling
// the context must make Do return promptly with context.Canceled instead of
// sleeping the remaining backoff.
func TestDoCancelDuringBackoffReturnsPromptly(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// A long backoff: if the bug is present, Do blocks for ~this long.
	const backoff = 2 * time.Second
	// Do must return far sooner than backoff once cancelled.
	const maxReturnTime = backoff / 4

	firstDialDone := make(chan struct{})
	errCh := make(chan error, 1)

	go func() {
		errCh <- retry.Do(ctx, 10, backoff, func(context.Context) error {
			select {
			case <-firstDialDone:
			default:
				close(firstDialDone)
			}
			return errors.New("down")
		})
	}()

	// Wait until the first dial has failed and Do is about to enter backoff.
	<-firstDialDone
	// Give Do a moment to be blocked in the backoff wait, then cancel.
	time.Sleep(20 * time.Millisecond)
	cancel()

	start := time.Now()
	select {
	case err := <-errCh:
		elapsed := time.Since(start)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err=%v, want errors.Is(err, context.Canceled)=true", err)
		}
		if elapsed >= maxReturnTime {
			t.Fatalf("Do returned after %v, want < %v (far less than backoff %v)", elapsed, maxReturnTime, backoff)
		}
	case <-time.After(backoff + time.Second):
		t.Fatalf("Do did not return within %v after cancel", backoff+time.Second)
	}
}
