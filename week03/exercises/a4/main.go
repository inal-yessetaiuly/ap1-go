package main

import (
	"fmt"
	"sync"

	"batchapp/batch"
)

func countChannelsLocal(books []batch.Book, after, workers int) (int, int) {
	jobs := make(chan batch.Book)
	results := make(chan int)
	var wg sync.WaitGroup

	for range max(1, workers) {
		wg.Add(1)
		go func() {
			defer wg.Done()

			local := 0
			for book := range jobs {
				if book.Year > after {
					local++
				}
			}
			results <- local // Одно сообщение после обработки всех полученных книг.
		}()
	}

	go func() {
		defer close(jobs)
		for _, book := range books {
			jobs <- book
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	total, messages := 0, 0
	for partial := range results {
		total += partial
		messages++
	}
	return total, messages
}

func main() {
	books := batch.Generate(1000)
	const after = 2000
	const workers = 4

	sequential := batch.CountSequential(books, after)
	total, messages := countChannelsLocal(books, after, workers)

	fmt.Println("sequential:", sequential)
	fmt.Println("worker pool:", total)
	fmt.Println("result messages:", messages)
	fmt.Println("equal:", sequential == total)
}
