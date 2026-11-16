package main

import "strings"

func wordPattern(pattern string, s string) bool {
	p2s := make(map[byte]string)
	s2p := make(map[string]byte)
	ss := strings.Split(s, " ")

	if len(pattern) != len(ss) {
		return false
	}

	for i := range len(pattern) {
		if _, exists := p2s[pattern[i]]; exists {
			if p2s[pattern[i]] != ss[i] {
				return false
			}
		}

		if _, exists := s2p[ss[i]]; exists {
			if s2p[ss[i]] != pattern[i] {
				return false
			}
		}

		p2s[pattern[i]] = ss[i]
		s2p[ss[i]] = pattern[i]
	}

	return true
}

func main() {

}
