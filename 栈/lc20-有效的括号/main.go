package main

import "fmt"

func isValid(s string) bool {
	m := map[byte]byte{
		'(': ')',
		'[': ']',
		'{': '}',
	}

	stack := []byte{}
	for i := 0; i < len(s); i++ {
		// 左括号直接入栈
		if _, exists := m[s[i]]; exists {
			stack = append(stack, s[i])
		} else if len(stack) == 0 {
			return false
		} else if m[stack[len(stack)-1]] != s[i] {
			return false
		} else {
			stack = stack[:len(stack)-1]
		}
	}

	return len(stack) == 0
}

func main() {
	s := "(]"
	fmt.Printf("isValid(s): %v\n", isValid(s))
}
