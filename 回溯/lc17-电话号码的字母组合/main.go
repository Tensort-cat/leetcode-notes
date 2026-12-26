package main

import "fmt"

func letterCombinations(digits string) []string {
	tab := []string{"abc", "def", "ghi", "jkl", "mno", "pqrs", "tuv", "wxyz"}
	record := []byte{}
	res := []string{}
	var dfs func(int)

	dfs = func(start int) {
		if len(record) == len(digits) {
			res = append(res, string(record))
			return
		}

		for i := start; i < len(digits); i++ {
			set := tab[digits[i]-'2']
			for j := 0; j < len(set); j++ {
				record = append(record, set[j])
				dfs(i + 1)
				record = record[:len(record)-1]
			}
		}
	}

	dfs(0)
	return res
}

func main() {
	digits := "23"
	fmt.Printf("letterCombinations(digits): %v\n", letterCombinations(digits))
}
