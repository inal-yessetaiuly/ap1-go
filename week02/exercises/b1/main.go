package main

import "fmt"

type Member struct {
	ID    int
	Name  string
	Email string
}

func main() {
	first := Member{
		ID:    1,
		Name:  "Inal",
		Email: "inal@example.com",
	}

	var second Member
	second.ID = 2
	second.Name = "Dana"
	second.Email = "dana@example.com"

	fmt.Printf("%+v\n", first)
	fmt.Printf("%+v\n", second)
}
