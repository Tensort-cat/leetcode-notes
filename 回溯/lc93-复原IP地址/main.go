package main

import (
	"fmt"
	"strconv"
	"strings"
)

func restoreIpAddresses(s string) []string {
	res := []string{}
	record := []string{}
	var isValid func(string) bool
	var dfs func(int)

	isValid = func(s string) bool {
		// 不能有前导零，值必须在0-255
		if s[0] == '0' && len(s) > 1 {
			return false
		}

		val, _ := strconv.Atoi(s)
		if val > 255 || val < 0 {
			return false
		}

		return true
	}

	dfs = func(start int) {
		if len(record) == 4 && start == len(s) {
			res = append(res, strings.Join(record, "."))
			return
		}

		for i := start; i < len(s); i++ {
			now := s[start : i+1]
			if !isValid(now) {
				break
			}
			record = append(record, now)
			dfs(i + 1)
			record = record[:len(record)-1]
		}
	}

	dfs(0)
	return res
}

func main() {
	s := "25525511135"
	fmt.Printf("restoreIpAddresses(s): %v\n", restoreIpAddresses(s))
}
