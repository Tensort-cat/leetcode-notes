package main

import "fmt"

func combinationSum(candidates []int, target int) [][]int {
	res := [][]int{}
	record := []int{}
	sum := 0
	var dfs func(int)

	dfs = func(start int) {
		if sum == target {
			tmp := make([]int, len(record))
			copy(tmp, record)
			res = append(res, tmp)
			return
		} else if sum > target {
			return
		}

		for i := start; i < len(candidates); i++ {
			record = append(record, candidates[i])
			sum += candidates[i]
			dfs(i)
			record = record[:len(record)-1]
			sum -= candidates[i]
		}
	}

	dfs(0)
	return res
}

func main() {
	candidates := []int{2, 3, 6, 7}
	target := 7
	fmt.Printf("combinationSum(candidates, target): %v\n", combinationSum(candidates, target))
}
