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
	mu := batch.CountMutex(books, after, 4)

	fmt.Println("sequential:", seq)
	fmt.Println("channels:", count, err)
	fmt.Println("mutex:", mu)
	fmt.Println("all equal:", err == nil && seq == count && count == mu)
}
