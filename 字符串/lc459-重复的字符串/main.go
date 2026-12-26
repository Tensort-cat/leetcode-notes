package main

import "fmt"

func repeatedSubstringPattern(s string) bool {
	for i := 0; i < len(s)/2; i++ {
		if len(s)%(i+1) != 0 { // 不能被整除的肯定不行
			continue
		}

		length := i + 1
		allMatch := true
		for j := length; j < len(s); j += length {
			match := true
			for k := 0; k < length; k++ {
				if s[k] != s[j+k] {
					match = false
					break
				}
			}

			if !match {
				allMatch = false
				break
			}
		}

		if allMatch {
			return true
		}
	}

	return false
}

func main() {
	s := "abcabcabcabc"
	fmt.Printf("repeatedSubstringPattern(s): %v\n", repeatedSubstringPattern(s))
}
