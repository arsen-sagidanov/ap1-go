package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

// show works with any Finder.
func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)

	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}

	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println("found:", b)
}

// fakeFinder is another type that implements Finder.
type fakeFinder struct{}

func (fakeFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{
		ID:     id,
		Title:  "Test Book",
		Author: "Nobody",
		Year:   2000,
	}, nil
}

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

	show(c, 2)
	show(c, 42)

	_, err = c.FindByID(42)
	fmt.Println(err)

	fmt.Println(errors.Is(err, catalog.ErrNotFound))

	show(fakeFinder{}, 7)
}
