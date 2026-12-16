package main

import "fmt"

func main() {
	books := []string{"The Go Programming Language", "Let's Go"}
	byID := map[int]int{42: 0, 7: 1}

	index, ok := byID[42]
	fmt.Println("ID 42:", index, ok)

	if ok {
		fmt.Println("Book:", books[index])
	}

	index, ok = byID[99]
	fmt.Println("ID 99:", index, ok)
}
