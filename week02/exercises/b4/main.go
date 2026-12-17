package main

import (
	"fmt"

	"catalogapp/catalog"
)

func main() {
	books := []catalog.Book{
		{Title: "Book A", Year: 2022},
		{Title: "Book B", Year: 2021},
		{Title: "Book C", Year: 2022},
	}

	counts := make(map[int]int)

	for _, book := range books {
		counts[book.Year]++
	}

	fmt.Println("Books from 2022:", counts[2022])
}
