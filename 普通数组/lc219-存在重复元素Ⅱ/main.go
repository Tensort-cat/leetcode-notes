package main

import "fmt"

func containsNearbyDuplicate(nums []int, k int) bool {
	hash := map[int]int{}
	for j := 0; j < len(nums); j++ {
		if i, exists := hash[nums[j]]; exists && j-i <= k {
			return true
		}

		hash[nums[j]] = j
	}

	return false
}

func main() {
	var n, k int
	fmt.Scan(&n)

	nums := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&nums[i])
	}

	fmt.Scan(&k)

	fmt.Printf("containsNearbyDuplicate(nums, k): %v\n", containsNearbyDuplicate(nums, k))
}
