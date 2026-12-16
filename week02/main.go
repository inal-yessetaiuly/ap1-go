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

	fmt.Println(book)
}
