package main

import (
	"fmt"
	"sync"

	"batchapp/batch"
)

type Counts struct {
	After2000  int
	Before1970 int
}

func CountChannels(books []batch.Book, workers int) Counts {
	jobs := make(chan batch.Book)
	results := make(chan Counts)
	var wg sync.WaitGroup

	for range max(1, workers) {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for book := range jobs {
				switch {
				case book.Year > 2000:
					results <- Counts{After2000: 1}
				case book.Year < 1970:
					results <- Counts{Before1970: 1}
				}
			}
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

	var total Counts
	for result := range results {
		total.After2000 += result.After2000
		total.Before1970 += result.Before1970
	}
	return total
}

func main() {
	books := batch.Generate(1000)
	counts := CountChannels(books, 4)

	fmt.Println("after 2000:", counts.After2000)
	fmt.Println("before 1970:", counts.Before1970)
}
