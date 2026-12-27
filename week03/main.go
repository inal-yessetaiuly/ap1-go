package main

import (
	"fmt"

	"batchapp/batch"
)

func main() {
	books := batch.Generate(1000)
	fmt.Println("sequential:", batch.CountSequential(books, 2000))
}
