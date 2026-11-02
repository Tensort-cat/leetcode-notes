package main

import "fmt"

func maxOperations(nums []int, k int) int {
	res := 0
	mark := make([]bool, len(nums))
	for i := 0; i < len(nums)-1; i++ {
		target := k - nums[i]
		if mark[i] || target <= 0 {
			continue
		}
		for j := i + 1; j < len(nums); j++ {
			if nums[j] == target && !mark[j] {
				res++
				mark[j] = true
				break
			}
		}
	}

	return res
}

func main() {
	var n, k int
	fmt.Scan(&n, &k)

	nums := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&nums[i])
	}

	fmt.Printf("maxOperations(nums, k): %v\n", maxOperations(nums, k))
}
