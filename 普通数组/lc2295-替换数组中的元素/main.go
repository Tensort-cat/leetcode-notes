package main

import "fmt"

func arrayChange(nums []int, operations [][]int) []int {
	num2Idx := make(map[int]int)
	for i, num := range nums {
		num2Idx[num] = i
	}

	for _, op := range operations {
		idx := num2Idx[op[0]]
		nums[idx] = op[1]
		num2Idx[op[1]] = idx
	}

	return nums
}

func main() {
	nums := []int{1, 2, 4, 6}
	operations := [][]int{{1, 3}, {4, 7}, {6, 1}}
	fmt.Printf("arrayChange(nums, operations): %v\n", arrayChange(nums, operations))
}
