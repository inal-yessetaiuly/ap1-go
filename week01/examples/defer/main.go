package main

import "fmt"

func main() {
	defer fmt.Println("first deferred")
	defer fmt.Println("second deferred")

	x := 1
	defer fmt.Println("x =", x)

	x = 2
	fmt.Println("body")
}
