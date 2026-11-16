package main

import (
	"fmt"
	"strconv"
)

func summaryRanges(nums []int) []string {
	res := []string{}
	if len(nums) == 0 {
		return res
	}

	left, right := 0, 1
	for right < len(nums) {
		if !(nums[right] == nums[right-1]+1 || nums[right] == nums[right-1]) {
			if nums[left] == nums[right-1] {
				res = append(res, strconv.Itoa(nums[left]))
			} else {
				res = append(res, fmt.Sprintf("%d->%d", nums[left], nums[right-1]))
			}
			left = right
		}
		right++
	}
	if nums[left] == nums[right-1] {
		res = append(res, strconv.Itoa(nums[left]))
	} else {
		res = append(res, fmt.Sprintf("%d->%d", nums[left], nums[right-1]))
	}

	return res
}

func main() {
	nums := []int{0, 2, 3, 4, 6, 8, 9}
	fmt.Printf("summaryRanges(nums): %v\n", summaryRanges(nums))
}
