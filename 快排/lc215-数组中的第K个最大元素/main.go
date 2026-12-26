package main

import (
	"fmt"
	"math/rand"
)

func partition(nums []int, left, right int) int {
	randomIdx := rand.Intn(right - left + 1)
	nums[left], nums[randomIdx] = nums[randomIdx], nums[left]
	pivot := nums[left]

	for left < right {
		for left < right && nums[right] > pivot {
			right--
		}
		if left < right {
			nums[left] = nums[right]
			left++
		}

		for left < right && nums[left] < pivot {
			left++
		}
		if left < right {
			nums[right] = nums[left]
			right--
		}
	}

	nums[left] = pivot
	return left
}

func findKthLargest(nums []int, k int) int {
	n := len(nums)
	targetIndex := n - k  // 第 k 大元素在升序数组中的下标是 n - k
	left, right := 0, n-1 // 闭区间
	for {
		i := partition(nums, left, right)
		if i == targetIndex {
			return nums[i]
		} else if i < targetIndex {
			left = i + 1
		} else {
			right = i - 1
		}
	}
}

func main() {
	var n, k int
	fmt.Scan(&n, &k)
	nums := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&nums[i])
	}

	fmt.Println(findKthLargest(nums, k))
}
