package main

import (
	"fmt"
	"sort"
)

// func hIndex(citations []int) int {
// 	cnt := make([]int, len(citations)+1)
// 	for i := range citations {
// 		for j := 0; j < len(cnt) && j <= citations[i]; j++ {
// 			cnt[j]++
// 		}
// 	}

// 	for i := len(cnt) - 1; i >= 0; i-- {
// 		if cnt[i] >= i {
// 			return i
// 		}
// 	}

// 	return 0
// }

func hIndex(citations []int) int {
	sort.Slice(citations, func(i, j int) bool {
		return citations[i] > citations[j]
	})

	for i, c := range citations {
		h := i + 1
		if c < h {
			return i
		}
	}

	return len(citations)
}

func main() {
	citations := []int{3, 0, 6, 1, 5}
	fmt.Printf("hIndex(citations): %v\n", hIndex(citations))
}
