package main

import "fmt"

type Shelf struct {
	titles []string
}

func (s *Shelf) Add(title string) {
	s.titles = append(s.titles, title)
}

func main() {
	sh := Shelf{}
	sh.Add("Go")
	fmt.Println(len(sh.titles))
}
