package main

import "fmt"

type Describer interface {
	Describe() string
}

type Book struct {
	Title string
	Year  int
}

func (b Book) Describe() string {
	return fmt.Sprintf("%s (%d)", b.Title, b.Year)
}

type Magazine struct {
	Name  string
	Issue int
}

func (m Magazine) Describe() string {
	return fmt.Sprintf("%s, issue %d", m.Name, m.Issue)
}

func printAll(items []Describer) {
	for _, item := range items {
		fmt.Println("_", item.Describe())
	}
}

func main() {
	printAll([]Describer{
		Book{Title: "Let's Go", Year: 2022},
		Magazine{Name: "Go Weekly", Issue: 43},
	})
}
