package main

import "fmt"

func kthDistinct(arr []string, k int) string {
	m := make(map[string]int)
	for _, s := range arr {
		m[s]++
	}

	cnt := 0
	for _, s := range arr {
		if m[s] == 1 {
			cnt++
			if cnt == k {
				return s
			}
		}
	}

	return ""
}

func main() {
	arr := []string{"d", "b", "c", "b", "c", "a"}
	k := 2
	fmt.Printf("kthDistinct(arr, k): %v\n", kthDistinct(arr, k))
}
