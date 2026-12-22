package main

import "fmt"

func main() {
	for i := 1; i <= 5; i++ {
		go func(n int) {
			fmt.Println("hello", n)
		}(i)
	}
}
