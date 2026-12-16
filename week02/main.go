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

	found, err := c.FindByID(2)

	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("found:", found)
	}

	missing, err := c.FindByID(42)
	fmt.Println(missing, err)

	fmt.Println("Books in catalog:", c.Len())

	for i, b := range c.All() {
		fmt.Println(i+1, b)
	}
}
