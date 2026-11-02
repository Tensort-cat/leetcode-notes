package main

import "fmt"

func threeSumClosest(nums []int, target int) int {
	res := 10000000
	tmp := 10000000
	for i := 0; i < len(nums)-2; i++ {
		for j := i + 1; j < len(nums)-1; j++ {
			for k := j + 1; k < len(nums); k++ {
				sum := nums[i] + nums[j] + nums[k]
				if abs(target-sum) < tmp {
					tmp = abs(target - sum)
					res = sum
				}
			}
		}
	}

	return res
}

func abs(x int) int {
	if x > 0 {
		return x
	}

	return -x
}

func main() {
	var n, target int
	fmt.Scan(&n, &target)
	nums := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&nums[i])
	}

	fmt.Printf("nums: %v\n", nums)
	fmt.Printf("threeSumClosest(nums, target): %v\n", threeSumClosest(nums, target))
}
