package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("book not found")

func findBook(books map[int]string, id int) (string, error) {
	title, ok := books[id]
	if !ok {
		return "", fmt.Errorf("find %d: %w", id, ErrNotFound)
	}
	return title, nil
}

func main() {
	books := map[int]string{
		42: "The Go Programming Language",
		7:  "Let's Go",
	}

	for _, id := range []int{7, 99} {
		title, err := findBook(books, id)
		if err != nil {
			fmt.Println("Error:", err)
			fmt.Println("Is book not found:", errors.Is(err, ErrNotFound))
			continue
		}
		fmt.Println("Book:", title)
	}
}
