package main

import (
	"context"
	"fmt"

	"batchapp/batch"
)

func main() {
	books := batch.Generate(1000)
	const after = 2000

	seq := batch.CountSequential(books, after)
	count, err := batch.CountChannels(context.Background(), books, after, 4)

	fmt.Println("sequential:", seq)
	fmt.Println("channels:", count, err)
	fmt.Println("equal:", seq == count && err == nil)
}
