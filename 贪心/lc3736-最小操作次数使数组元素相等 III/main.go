package main

import "fmt"

func minMoves(nums []int) int {
	// 先找到最大值
	m := 0
	for i := range nums {
		m = max(nums[i], m)
	}

	res := 0
	for i := range nums {
		res += m - nums[i]
	}

	return res
}

func main() {
	var n int
	fmt.Scan(&n)

	nums := make([]int, n)
	for i := range n {
		fmt.Scan(&nums[i])
	}

	fmt.Println(minMoves(nums))
}
