package main

import "fmt"

func isSubsequence(s string, t string) bool {
	pS, pT := 0, 0

	for pS < len(s) && pT < len(t) {
		for pT < len(t) && t[pT] != s[pS] {
			pT++
		}
		if pT < len(t) {
			pS++
		}
		pT++
	}

	return pS >= len(s)
}

func main() {
	s := "abc"
	t := "ahbgdc"
	fmt.Printf("isSubsequence(s, t): %v\n", isSubsequence(s, t))
}
