package main

import (
	"fmt"
	"sync"

	"batchapp/batch"
)

func countByYear(books []batch.Book, after, workers int) map[int]int {
	jobs := make(chan batch.Book)
	years := make(chan int)
	var wg sync.WaitGroup

	for range max(1, workers) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for book := range jobs {
				if book.Year > after {
					years <- book.Year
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
		close(years)
	}()

	counts := make(map[int]int)
	for year := range years {
		counts[year]++
	}
	return counts
}

func main() {
	books := batch.Generate(1000)
	counts := countByYear(books, 2000, 4)

	total := 0
	for year := 2001; year <= 2025; year++ {
		fmt.Printf("%d: %d\n", year, counts[year])
		total += counts[year]
	}
	fmt.Println("total:", total)
}
