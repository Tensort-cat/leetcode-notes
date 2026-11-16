package main

import "fmt"

func longestMonotonicSubarray(nums []int) int {
	res := 0

	left, right := 0, 1
	for right < len(nums) {
		if nums[right] <= nums[right-1] {
			res = max(res, right-left)
			left = right
		}
		right++
	}
	res = max(res, right-left)

	left, right = 0, 1
	for right < len(nums) {
		if nums[right] >= nums[right-1] {
			res = max(res, right-left)
			left = right
		}
		right++
	}
	res = max(res, right-left)

	return res
}

func main() {
	nums := []int{3, 2, 1}
	fmt.Printf("longestMonotonicSubarray(nums): %v\n", longestMonotonicSubarray(nums))
}
