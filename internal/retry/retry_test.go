package retry_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/dialretry/internal/retry"
)

func TestDoSuccess(t *testing.T) {
	err := retry.Do(context.Background(), 3, time.Millisecond, func(ctx context.Context) error {
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDoRespectsCancelDuringBackoff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	n := 0
	started := make(chan struct{})
	errCh := make(chan error, 1)
	go func() {
		errCh <- retry.Do(ctx, 5, 200*time.Millisecond, func(context.Context) error {
			n++
			if n == 1 {
				close(started)
			}
			return errors.New("down")
		})
	}()
	<-started
	cancel()
	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err=%v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Do did not return after cancel")
	}
}
