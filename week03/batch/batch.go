package batch

import "fmt"

type Book struct {
	ID    int
	Title string
	Year  int
}

func Generate(n int) []Book {
	books := make([]Book, n) // Готовим срез на n книг.

	for i := range books {
		books[i] = Book{
			ID:    i + 1, // Индексы идут с 0, а ID с 1.
			Title: fmt.Sprintf("Book %d", i+1),
			Year:  1950 + i%76, // Годы повторяются от 1950 до 2025.
		}
	}

	return books
}

func CountSequential(books []Book, after int) int {
	total := 0

	for _, book := range books { // Берём по одной книге.
		if book.Year > after {
			total++ // Прибавляем 1, если книга вышла после указанного года.
		}
	}

	return total
}
