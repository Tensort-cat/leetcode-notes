package main

import "fmt"

func maximumSum(nums []int) int {
	var posSum func(x int) int
	posSum = func(x int) int {
		sum := 0
		for x > 0 {
			sum += x % 10
			x /= 10
		}

		return sum
	}

	res := -1
	set := make(map[int][]int)
	for i := 0; i < len(nums); i++ {
		iSum := posSum(nums[i])
		if len(set[iSum]) < 2 {
			set[iSum] = append(set[iSum], nums[i])
			if len(set[iSum]) == 2 {
				res = max(res, set[iSum][0]+set[iSum][1])
			}
			continue
		}

		// 优先替换掉小的一个
		minIndex := 0
		if set[iSum][0] > set[iSum][1] {
			minIndex = 1
		}

		if nums[i] > set[iSum][minIndex] {
			set[iSum][minIndex] = nums[i]
			// 替换掉了重新计算
			res = max(res, set[iSum][0]+set[iSum][1])
		}
	}

	return res
}

func main() {
	var n int
	fmt.Scan(&n)

	nums := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&nums[i])
	}

	fmt.Printf("maximumSum(nums): %v\n", maximumSum(nums))
}
