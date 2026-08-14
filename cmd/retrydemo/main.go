package main

import (
	"context"
	"fmt"
	"time"

	"example.com/dialretry/internal/retry"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	err := retry.Do(ctx, 10, 100*time.Millisecond, func(context.Context) error {
		return fmt.Errorf("down")
	})
	fmt.Println(err)
}
