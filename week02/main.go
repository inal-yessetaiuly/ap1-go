package main

import (
	"fmt"

	"catalogapp/catalog"
)

func main() {
	book := catalog.Book{
		ID:     2,
		Title:  "Let's Go",
		Author: "Alex Edwards",
		Year:   2022,
	}

	c := catalog.New()

	if err := c.Add(book); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Added:", book)

	if err := c.Add(book); err != nil {
		fmt.Println(err)
	}

	for _, id := range []int{2, 42} {
		found, err := c.FindByID(id)
		if err != nil {
			fmt.Println(err)
			continue
		}

		fmt.Println("Found:", found)
	}

	fmt.Println("Books in catalog:", c.Len())

	for i, book := range c.All() {
		fmt.Println(i+1, book)
	}
}
