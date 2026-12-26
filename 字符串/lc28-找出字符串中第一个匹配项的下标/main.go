package main

import "fmt"

func strStr(haystack string, needle string) int {
	if haystack == needle {
		return 0
	}

	for i := 0; i <= len(haystack)-len(needle); i++ {
		for j := 0; j < len(needle); j++ {
			if needle[j] != haystack[i+j] {
				break
			}
			if j == len(needle)-1 {
				return i
			}
		}
	}

	return -1
}

func main() {
	haystack := "leetcode"
	needle := "leeto"
	fmt.Printf("strStr(haystack, needle): %v\n", strStr(haystack, needle))
}
