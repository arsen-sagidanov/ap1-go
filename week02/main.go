package main

import (
	"fmt"

	"catalogapp/catalog"
)

func main() {

	c := catalog.New()

	b1 := catalog.Book{
		ID:     1,
		Title:  "Learning GO",
		Author: "Arsen",
		Year:   2026,
	}

	b2 := catalog.Book{
		ID:     2,
		Title:  "Let's GO",
		Author: "Alex Edwards",
		Year:   2025,
	}

	fmt.Println(c.Add(b1))
	fmt.Println(c.Add(b2))
}
