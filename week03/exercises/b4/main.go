package main

import (
	"fmt"
	"sync"
)

func squares(nums []int) []int {
	res := make([]int, len(nums))
	var wg sync.WaitGroup

	for i, n := range nums {
		wg.Add(1)

		go func(index, value int) {
			defer wg.Done()
			res[index] = value * value // Пишем квадрат на место исходного числа.
		}(i, n)
	}

	wg.Wait()
	return res
}

func main() {
	fmt.Println(squares([]int{3, 1, 4, 2}))
}
