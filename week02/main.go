package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

func show(f catalog.Finder, id int) {
	book, err := f.FindByID(id)
	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("found:", book)
}

type fakeFinder struct{}

func (fakeFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{
		ID:     id,
		Title:  "Test Book",
		Author: "Nobody",
		Year:   2000,
	}, nil
}

type emptyFinder struct{}

func (emptyFinder) FindByID(_ int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

func main() {
	c := catalog.New()

	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 1, Title: "Duplicate Book", Author: "Someone", Year: 2020},
	}

	for _, book := range books {
		if err := c.Add(book); err != nil {
			fmt.Println("error:", err)
		}
	}

	fmt.Println("books in catalog:", c.Len())
	for i, book := range c.All() {
		fmt.Println(i+1, book)
	}

	show(c, 2)
	show(c, 42)

	_, err := c.FindByID(42)
	fmt.Println(err)
	fmt.Println(errors.Is(err, catalog.ErrNotFound))

	show(fakeFinder{}, 7)
	show(emptyFinder{}, 99)

	if err := c.Rename(2, "Go Practice"); err != nil {
		fmt.Println(err)
	} else {
		show(c, 2)
	}

	if err := c.Rename(99, "New title"); err != nil {
		fmt.Println(err)
	}

	fmt.Println("Search: gO")
	for _, book := range c.Search("gO") {
		fmt.Println(book)
	}

	if err := c.Add(catalog.Book{
		ID:     3,
		Title:  "Learning Go",
		Author: "Jon Bodner",
		Year:   2024,
	}); err != nil {
		fmt.Println(err)
		return
	}

	if err := c.Remove(2); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Books after removal:", c.Len())
	show(c, 3)
	show(c, 2)

	sliceCatalog := SliceCatalog{books: c.All()}

	fmt.Println("Slice catalog:")
	show(sliceCatalog, 3)
	show(sliceCatalog, 2)
}

type SliceCatalog struct {
	books []catalog.Book
}

func (c SliceCatalog) FindByID(id int) (catalog.Book, error) {
	for _, book := range c.books {
		if book.ID == id {
			return book, nil
		}
	}

	return catalog.Book{}, fmt.Errorf("find %d: %w", id, catalog.ErrNotFound)
}
