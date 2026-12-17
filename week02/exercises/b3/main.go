package main

import "fmt"

func main() {
	scores := map[string]int{"aigerim": 0, "daniyar": 85}

	for _, name := range []string{"aigerim", "daniyar", "timur"} {
		score, ok := scores[name]

		switch {
		case !ok:
			fmt.Printf("%s: no such student\n", name)
		case score == 0:
			fmt.Printf("%s: score 0 (present)\n", name)
		default:
			fmt.Printf("%s: score %d\n", name, score)
		}
	}
}
