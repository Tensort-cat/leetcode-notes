package main

import "fmt"

func lengthOfLongestSubstring(s string) int {
	left, right := 0, 0
	res := 0

	idxs := [128]int{}
	for i := range 128 {
		idxs[i] = -1
	}

	for right < len(s) {
		if idxs[s[right]] == -1 {
			idxs[s[right]] = right
		} else {
			for ; left < idxs[s[right]]+1; left++ {
				idxs[s[left]] = -1
			}
			idxs[s[right]] = right
		}

		res = max(res, right-left+1)
		right++
	}

	return res
}

func main() {
	var s string
	fmt.Scan(&s)
	fmt.Println(lengthOfLongestSubstring(s))
}
