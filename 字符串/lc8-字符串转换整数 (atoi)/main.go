package main

import (
	"fmt"
	"math"
)

func myAtoi(s string) int {
	n := len(s)
	if n == 0 {
		return 0
	}
	ptr := 0
	var sign int
	// 跳过空格
	for ptr < n && s[ptr] == ' ' {
		ptr++
	}

	// 读取符号
	if ptr < n && s[ptr] == '+' {
		sign = 1
		ptr++
	} else if ptr < n && s[ptr] == '-' {
		sign = -1
		ptr++
	} else {
		sign = 1
	}

	// 跳过前导零
	for ptr < n && s[ptr] == '0' {
		ptr++
	}

	// 第一个有效位是否是非数字
	if ptr < n && !(s[ptr] >= '0' && s[ptr] <= '9') {
		return 0
	}

	// 一直遍历到第一个非数字或结尾或溢出
	res := 0
	for ptr < n && s[ptr] >= '0' && s[ptr] <= '9' {
		if math.MaxInt32/10 < res {
			if sign == 1 {
				return math.MaxInt32
			} else {
				return math.MinInt32
			}
		}
		res *= 10

		add := int(s[ptr] - '0')
		switch sign {
		case 1:
			if math.MaxInt32-add < res {
				return math.MaxInt32
			}
		case -1:
			if math.MinInt32+add > -res {
				return math.MinInt32
			}
		}
		res += add
		ptr++
	}

	return res * sign
}

func main() {
	s := "91283472332"
	fmt.Printf("myAtoi(s): %v\n", myAtoi(s))
}
