package main

import "fmt"

func findSubsequences(nums []int) [][]int {
	res := [][]int{}
	record := []int{}
	var dfs func(int)

	dfs = func(start int) {
		if len(record) >= 2 {
			tmp := make([]int, len(record))
			copy(tmp, record)
			res = append(res, tmp)
		}

		used := make(map[int]bool)
		for i := start; i < len(nums); i++ {
			// 去重
			if used[nums[i]] {
				continue
			}
			if len(record) == 0 || nums[i] >= record[len(record)-1] {
				record = append(record, nums[i])
				used[nums[i]] = true
				dfs(i + 1)
				record = record[:len(record)-1]
			}
		}
	}

	dfs(0)
	return res
}

func main() {
	nums := []int{4, 6, 7, 7}
	fmt.Printf("findSubsequences(nums): %v\n", findSubsequences(nums))
}
