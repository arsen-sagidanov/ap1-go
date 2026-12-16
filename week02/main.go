package main

import (
	"fmt"

	"catalogapp/catalog"
)

func main() {
	book1 := catalog.Book{
		ID:     1,
		Title:  "Learning GO",
		Author: "Arsen",
		Year:   2026,
	}

	book2 := catalog.Book{
		ID:     2,
		Title:  "Let's GO",
		Author: "Alex Edwards",
		Year:   2025,
	}

	fmt.Println(book1)
	fmt.Println(book2)
}
