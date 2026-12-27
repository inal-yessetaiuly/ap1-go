package main

import (
	"context"
	"fmt"
	"time"

	"batchapp/batch"
)

func main() {
	books := batch.Generate(1_000_000)
	const after = 2000
	const workers = 4

	start := time.Now()
	sequential := batch.CountSequential(books, after)
	sequentialTime := time.Since(start)

	start = time.Now()
	channels, err := batch.CountChannels(context.Background(), books, after, workers)
	channelsTime := time.Since(start)

	start = time.Now()
	mutex := batch.CountMutex(books, after, workers)
	mutexTime := time.Since(start)

	fmt.Printf("sequential: %d in %v\n", sequential, sequentialTime)
	fmt.Printf("channels:   %d in %v (error: %v)\n", channels, channelsTime, err)
	fmt.Printf("mutex:      %d in %v\n", mutex, mutexTime)
	fmt.Println("all equal:", err == nil && sequential == channels && channels == mutex)
}
