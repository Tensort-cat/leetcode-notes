package main

import (
	"fmt"
)

func findAnagrams(s string, p string) []int {
	res := []int{}
	var sCnt, pCnt [26]int
	pLen := len(p)

	for i := range pLen {
		pCnt[p[i]-'a']++
	}

	left, right := 0, 0
	for right < len(s) {
		if left < right-pLen+1 {
			sCnt[s[left]-'a']--
			left++
		}
		sCnt[s[right]-'a']++
		if sCnt == pCnt {
			res = append(res, left)
		}
		right++
	}

	return res
}

func main() {
	fmt.Println(findAnagrams("abab", "ab"))
}
