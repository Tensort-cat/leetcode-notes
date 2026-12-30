package main

import (
	"fmt"
	"sort"
)

func subsetsWithDup(nums []int) [][]int {
	sort.Ints(nums)
	res := [][]int{}
	record := []int{}
	used := make([]bool, len(nums))
	var dfs func(int)

	dfs = func(start int) {
		tmp := make([]int, len(record))
		copy(tmp, record)
		res = append(res, tmp)

		for i := start; i < len(nums); i++ {
			if i > 0 && nums[i] == nums[i-1] && !used[i-1] {
				continue
			}
			record = append(record, nums[i])
			used[i] = true
			dfs(i + 1)
			record = record[:len(record)-1]
			used[i] = false
		}
	}

	dfs(0)
	return res
}

func main() {
	nums := []int{1, 2, 2}
	fmt.Printf("subsetsWithDup(nums): %v\n", subsetsWithDup(nums))
}
