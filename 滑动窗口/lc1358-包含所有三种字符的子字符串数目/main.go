package main

import "fmt"

func numberOfSubstrings(s string) int {
	cnt := [3]int{}
	left := 0
	res := 0

	for right := 0; right < len(s); right++ {
		cnt[s[right]-'a']++

		for cnt[0] > 0 && cnt[1] > 0 && cnt[2] > 0 {
			res += len(s) - right
			cnt[s[left]-'a']--
			left++
		}
	}

	return res
}

func main() {
	var s string
	fmt.Scan(&s)
	fmt.Printf("s: %v\n", s)
	fmt.Printf("numberOfSubstrings(s): %v\n", numberOfSubstrings(s))
}
