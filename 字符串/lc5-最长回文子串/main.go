package main

func longestPalindrome(s string) string {
	n := len(s)
	ansLeft, ansRight := 0, 0

	// 奇回文串
	for i := range n {
		l, r := i, i
		for l >= 0 && r < n && s[l] == s[r] {
			l--
			r++
		}
		if r-l-1 > ansRight-ansLeft+1 {
			ansLeft = l + 1
			ansRight = r - 1 // 左闭右开区间
		}
	}

	// 偶回文串
	for i := range n - 1 {
		l, r := i, i+1
		for l >= 0 && r < n && s[l] == s[r] {
			l--
			r++
		}
		if r-l-1 > ansRight-ansLeft+1 {
			ansLeft = l + 1
			ansRight = r - 1 // 左闭右开区间
		}
	}

	return s[ansLeft : ansRight+1]
}
