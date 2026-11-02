package main

import "fmt"

func getLargestOutlier(nums []int) int {
	res := -9999
	n := len(nums)
	full := n - 2

	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if j == i {
				continue
			}
			target := nums[i]
			collected := 0
			for k := 0; k < n; k++ {
				if k == i || k == j {
					continue
				}

				target -= nums[k]
				collected++
				if target == 0 && collected == full {
					res = max(res, nums[j])
					break
				}
			}
		}
	}

	return res
}

func main() {
	nums := []int{-108, -108, -517}
	fmt.Printf("getLargestOutlier(nums): %v\n", getLargestOutlier(nums))
}
