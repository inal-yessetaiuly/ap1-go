package main

import "fmt"

type Book struct {
	Title string
	Year  int
}

func (b Book) Age(now int) int {
	return now - b.Year
}

func (b *Book) Rename(title string) {
	b.Title = title
}

func main() {
	book := Book{Title: "Let's Go", Year: 2022}

	fmt.Println("Age:", book.Age(2026))

	book.Rename("Go Catalog")
	fmt.Println("Title", book.Title)
}
