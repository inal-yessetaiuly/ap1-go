package main

import (
	"errors"
	"fmt"
	"time"
)

func firstOrTimeout(ch <-chan string, d time.Duration) (string, error) {
	select {
	case value, ok := <-ch:
		if !ok {
			return "", errors.New("channel closed")
		}
		return value, nil
	case <-time.After(d):
		return "", errors.New("timeout")
	}
}

func main() {
	ready := make(chan string, 1)
	ready <- "ping"

	value, err := firstOrTimeout(ready, time.Second)
	fmt.Printf("value: %q, error: %v\n", value, err)

	empty := make(chan string)
	value, err = firstOrTimeout(empty, 20*time.Millisecond)
	fmt.Printf("value: %q, error: %v\n", value, err)
}
