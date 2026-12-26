package main

import "fmt"

func combinationSum3(k int, n int) [][]int {
	record := []int{}
	sum := 0
	res := [][]int{}
	var dfs func(int)
	dfs = func(start int) {
		if len(record) == k {
			if sum == n {
				tmp := make([]int, k)
				copy(tmp, record)
				res = append(res, tmp)
			}
			return
		}

		for i := start; i <= 9; i++ {
			record = append(record, i)
			sum += i
			dfs(i + 1)
			record = record[:len(record)-1]
			sum -= i
		}
	}

	dfs(1)
	return res
}

func main() {
	k := 3
	n := 7
	fmt.Printf("combinationSum3(k, n): %v\n", combinationSum3(k, n))
}
