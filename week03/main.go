package main

import (
	"context"
	"flag"
	"fmt"
	"runtime"
	"sync"
	"time"

	"batchapp/batch"
)

func countRacy(books []batch.Book, after, workers int) int {
	if workers <= 1 {
		return batch.CountSequential(books, after)
	}

	var wg sync.WaitGroup
	total := 0
	size := (len(books)-1)/workers + 1

	for start := 0; start < len(books); start += size {
		end := min(start+size, len(books))
		wg.Add(1)

		go func(part []batch.Book) {
			defer wg.Done()

			for _, book := range part {
				if book.Year > after {
					total++ // Здесь намеренно убрали Lock и Unlock.
				}
			}
		}(books[start:end])
	}

	wg.Wait()
	return total
}

func main() {
	mode := flag.String("mode", "all", "all | racy | cancel")
	flag.Parse() // Читаем -mode из команды запуска.

	books := batch.Generate(1000)
	const after = 2000
	const workers = 4

	switch *mode {
	case "racy":
		fmt.Println("racy:", countRacy(books, after, workers))

	case "cancel":
		before := runtime.NumGoroutine()
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // Закрываем ctx.Done() до запуска подсчёта.

		n, err := batch.CountChannels(ctx, books, after, workers)
		time.Sleep(10 * time.Millisecond)

		fmt.Println("counted before stop:", n)
		fmt.Println("error:", err)
		fmt.Println("all workers exited:", runtime.NumGoroutine() == before)

	default:
		seq := batch.CountSequential(books, after)
		count, err := batch.CountChannels(context.Background(), books, after, workers)
		mu := batch.CountMutex(books, after, workers)

		fmt.Println("sequential:", seq)
		fmt.Println("channels:", count, err)
		fmt.Println("mutex:", mu)
		fmt.Println("all equal:", err == nil && seq == count && count == mu)
	}
}
