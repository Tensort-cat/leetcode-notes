package main

import "fmt"

func isPalindrome(s string) bool {
	chars := []byte{}
	for i := range s {
		if isVaild(s[i]) {
			if s[i] >= 'A' && s[i] <= 'Z' {
				chars = append(chars, s[i]+32)
			} else {
				chars = append(chars, s[i])
			}

		}
	}

	for i := 0; i < len(chars)/2; i++ {
		if chars[i] != chars[len(chars)-i-1] {
			return false
		}
	}

	return true
}

func isVaild(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9'
}

func main() {
	s := " "
	fmt.Printf("isPalindrome(s): %v\n", isPalindrome(s))
}
