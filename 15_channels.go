//go:build ignore

// Channels pass values between goroutines. The sender closes the channel.
package main

import (
	"context"
	"fmt"
	"time"
)

func produce(ctx context.Context) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 1; i <= 3; i++ {
			select {
			case out <- i * 10:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	for v := range produce(ctx) {
		fmt.Println(v)
	}
}
