package main

import (
	"flag"
	"fmt"
	"sync"

	"batchapp/batch"
)

func collectTitles(books []batch.Book, useMutex bool) []string {
	titles := make([]string, 0, len(books))
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, book := range books {
		wg.Add(1)
		go func(title string) {
			defer wg.Done()

			if useMutex {
				mu.Lock()
				defer mu.Unlock()
			}

			titles = append(titles, title)
		}(book.Title)
	}

	wg.Wait()
	return titles
}

func main() {
	racy := flag.Bool("racy", false, "run without a mutex")
	flag.Parse()

	books := batch.Generate(1000)
	titles := collectTitles(books, !*racy)
	fmt.Println("titles:", len(titles))
}
