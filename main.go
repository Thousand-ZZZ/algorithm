package main

import (
	"fmt"

	"algorithm/maxSlidingWindow"
)

func main() {
	nums := []int{1, 3, -1, -3, 5, 3, 6, 7}
	k := 3
	fmt.Println(maxSlidingWindow.MaxSlidingWindow(nums, k))
}
