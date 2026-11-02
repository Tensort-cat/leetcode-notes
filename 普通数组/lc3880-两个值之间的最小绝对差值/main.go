package main

import "math"

func minAbsoluteDifference(nums []int) int {
	res := math.MaxInt

	lastIndex := 0
	// 找到第一个非零位置
	for lastIndex < len(nums) && nums[lastIndex] == 0 {
		lastIndex++
	}
	for i := lastIndex + 1; i < len(nums); i++ {
		if nums[i] != 0 {
			if nums[i] != nums[lastIndex] {
				res = min(res, i-lastIndex)
			}
			lastIndex = i
		}
	}

	if res == math.MaxInt {
		return -1
	}

	return res
}
