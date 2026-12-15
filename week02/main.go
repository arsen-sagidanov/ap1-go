package main

import "fmt"

func main() {

	type Book struct {
		ID     int
		Title  string
		Author string
		Year   int
	}

	b1 := Book{
		ID:     1,
		Title:  "Learning GO",
		Author: "Arsen",
		Year:   2026,
	}

	fmt.Printf("%+v\n", b1)
}
