package main

import (
	"fmt"
	"sync"
)

func squares(nums []int) []int {
	var wg sync.WaitGroup

	res := make([]int, len(nums))

	for i, s := range nums {
		wg.Add(1)

		go func(i, s int) {
			defer wg.Done()

			res[i] = s * s
		}(i, s)
	}

	wg.Wait()

	return res
}

func main() {
	nums := []int{2, 4, 3, 5}

	result := squares(nums)

	fmt.Println(result)
}
