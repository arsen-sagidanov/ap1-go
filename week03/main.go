package main

import "fmt"

func main() {
	ch := make(chan string, 1)

	ch <- "ping"
	close(ch)
	for value := range ch {
		fmt.Println(value)
	}

}
