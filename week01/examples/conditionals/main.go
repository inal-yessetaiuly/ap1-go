package main

import "fmt"

func main() {
	limits := map[string]int{
		"guest": 7,
	}

	if days, ok := limits["guest"]; ok && days > 0 {
		fmt.Println("guest limit", days)
	}
	days := 14

	switch {
	case days <= 0:
		fmt.Println("invalid")
	case days > 30:
		fmt.Println("too long")
	default:
		fmt.Println("ok")
	}
}
