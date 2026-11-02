package main

import (
	"fmt"
	"sort"
)

func findMaxK(nums []int) int {
	sort.Ints(nums)
	if nums[len(nums)-1] < 0 {
		return -1
	}

	for i := len(nums) - 1; i >= 0 && nums[i] > 0; i-- {
		for j := 0; j < i && nums[j] < 0; j++ {
			if nums[j] == -nums[i] {
				return nums[i]
			}
		}
	}

	return -1
}

func main() {
	var n int
	fmt.Scan(&n)

	nums := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&nums[i])
	}

	fmt.Printf("findMaxK(nums): %v\n", findMaxK(nums))
}
