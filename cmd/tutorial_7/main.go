package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	var ctx = context.Background()

	ctxWithTimeout, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	done := make(chan bool)
	go func() {
		time.Sleep(2 * time.Second)
		close(done)
	}()

	select {
	case <-done:
		fmt.Println("Done")
	case <-ctxWithTimeout.Done():
		fmt.Println("Timeout")
	}
}
