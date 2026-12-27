package main

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"batchapp/batch"
)

func main() {
	books := batch.Generate(1000)

	before := runtime.NumGoroutine()
	ctx, cancel := context.WithTimeout(context.Background(), time.Microsecond)
	defer cancel()

	count, err := batch.CountChannelsWithDelay(ctx, books, 2000, 4, time.Millisecond)
	time.Sleep(10 * time.Millisecond)

	fmt.Println("partial count:", count)
	fmt.Println("error:", err)
	fmt.Println("all workers exited:", runtime.NumGoroutine() == before)
}
