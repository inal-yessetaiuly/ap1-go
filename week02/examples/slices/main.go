package main

import "fmt"

func main() {
	var s []int
	fmt.Printf("start: len=%d cap=%d %v\n", len(s), cap(s), s)

	for i := 1; i <= 5; i++ {
		s = append(s, i*10)
		fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)
	}
}
