package main

import (
	"fmt"
	"math"
)

func minimumAverageDifference(nums []int) int {
	idx, val := len(nums), math.MaxInt
	sum := 0
	for _, num := range nums {
		sum += num
	}

	leftSum := 0
	n := len(nums)
	for i, num := range nums {
		leftSum += num
		leftDiff := leftSum / (i + 1)
		rightSum := sum - leftSum

		div := n - i - 1
		var rightDiff int
		if div == 0 {
			rightDiff = 0
		} else {
			rightDiff = rightSum / div
		}

		diff := absDiff(leftDiff, rightDiff)
		if diff < val {
			val = diff
			idx = i
		}
	}

	return idx
}

func absDiff(x, y int) int {
	ret := x - y
	if ret > 0 {
		return ret
	}

	return -ret
}

func main() {
	nums := []int{2, 5, 3, 9, 5, 3}
	fmt.Println(minimumAverageDifference(nums))
}
