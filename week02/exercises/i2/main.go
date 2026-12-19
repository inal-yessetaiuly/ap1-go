package main

import (
	"fmt"

	"catalogapp/catalog"
)

func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	grouped := make(map[string][]catalog.Book)

	for _, book := range books {
		grouped[book.Author] = append(grouped[book.Author], book)
	}

	return grouped
}

func main() {
	books := []catalog.Book{
		{Title: "Let's Go", Author: "Alex Edwards"},
		{Title: "Learning Go", Author: "Jon Bodner"},
		{Title: "Let's Go Further", Author: "Alex Edwards"},
	}

	grouped := byAuthor(books)

	for _, book := range grouped["Alex Edwards"] {
		fmt.Println(book.Title)
	}
}
