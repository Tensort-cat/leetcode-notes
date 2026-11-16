package main

import "fmt"

func isIsomorphic(s string, t string) bool {
	hs1 := make(map[byte]byte)
	hs2 := make(map[byte]byte)

	for i := range s {
		if _, exists := hs1[s[i]]; exists {
			if hs1[s[i]] != t[i] {
				return false
			}
		}

		if _, exists := hs2[t[i]]; exists {
			if hs2[t[i]] != s[i] {
				return false
			}
		}

		hs1[s[i]] = t[i]
		hs2[t[i]] = s[i]
	}

	return true
}

func main() {
	s := "badc"
	t := "baba"
	fmt.Printf("isIsomorphic(s, t): %v\n", isIsomorphic(s, t))
}
