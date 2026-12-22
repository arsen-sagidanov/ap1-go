package main

import (
	"fmt"
)

func main() {
	ch := make(chan int, 2)
	ch <- 10
	ch <- 20
	close(ch)

	for numbers := range ch {
		fmt.Print(numbers, " ")
	}

	numbers, ok := <-ch
	fmt.Println(numbers, ok)
}
