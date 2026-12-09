package main

import "fmt"

func main() {
	fmt.Println("1. Classic")
	for i := 0; i < 3; i++ {
		fmt.Println(i)
	}

	fmt.Println("2. Condition-only")
	n := 1
	for n < 100 {
		n *= 2
	}
	fmt.Println(n)

	fmt.Println("3. Range over slice")
	for i, d := range []int{7, 0, -3} {
		fmt.Println(i, d)
	}

	fmt.Println("4. Range over integer")
	for i := range 3 {
		fmt.Println(i)
	}
}
