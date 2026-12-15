package main

import "fmt"

type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

func main() {
	b1 := Book{
		ID:     1,
		Title:  "Learning Go",
		Author: "Jon Bodner",
		Year:   2024,
	}

	b2 := Book{ID: 2, Title: "Let's Go"}

	var b3 Book
	b3.ID = 3
	b3.Title = "Concurrency in Go"

	b4 := Book{
		4,
		"The Go Programming Language",
		"Donovan & Kernighan",
		2015,
	}

	fmt.Printf("b1: %+v\n", b1)
	fmt.Printf("b2: %+v\n", b2)
	fmt.Printf("b3: %+v\n", b3)
	fmt.Printf("b4: %+v\n", b4)

	b5 := b1
	b5.Title = "Copy"
	fmt.Println("titles:", b1.Title, "|", b5.Title)

	p := &b1
	p.Year = 2021
	fmt.Println("b1.Year:", b1.Year)
	fmt.Println("b5.Year:", b5.Year)
}
