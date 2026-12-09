package main

import "fmt"

func main() {
	var title string
	year := 2024
	price := 9.5
	total := float64(year) * price

	const MaxDays = 30

	fmt.Println("title:", title)
	fmt.Println("year:", year)
	fmt.Println("price:", price)
	fmt.Println("total:", total)
	fmt.Println("MaxDays:", MaxDays)
}
