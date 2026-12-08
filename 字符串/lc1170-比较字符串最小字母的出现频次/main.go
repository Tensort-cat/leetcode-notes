package main

import (
	"fmt"
	"sort"
)

func f(s string) int {
	// 先找出字典序最小的字母
	minLetter := byte('z' + 1)
	cnt := make(map[byte]int)

	for i := 0; i < len(s); i++ {
		cnt[s[i]]++
		if s[i] < minLetter {
			minLetter = s[i]
		}
	}

	return cnt[minLetter]
}

func numSmallerByFrequency(queries []string, words []string) []int {
	fWs := make([]int, len(words))
	fQs := make([]int, len(queries))

	for i, querie := range queries {
		fQs[i] = f(querie)
	}
	for i, word := range words {
		fWs[i] = f(word)
	}

	res := make([]int, len(queries))
	sort.Ints(fWs)

	// for i, q := range fQs {
	// 	for j, w := range fWs {
	// 		if q < w {
	// 			res[i] = len(words) - j
	// 			break
	// 		}
	// 	}
	// }

	for i, q := range fQs {
		left, right := 0, len(fWs)

		for left < right {
			mid := left + (right-left)/2
			if fWs[mid] <= q {
				left = mid + 1
			} else {
				right = mid
			}
		}

		res[i] = len(fWs) - left
	}

	return res
}

func main() {
	queries := []string{"bbb", "cc"}
	words := []string{"a", "aa", "aaa", "aaaa"}

	fmt.Printf("numSmallerByFrequency(queries, words): %v\n", numSmallerByFrequency(queries, words))
}
