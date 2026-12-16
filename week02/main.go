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
}
