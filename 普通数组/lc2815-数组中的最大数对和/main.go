package main

import "fmt"

func maxSum(nums []int) int {
	hash := make(map[int]int)
	res := -1

	for _, num := range nums {
		mpn := maxPosNum(num)
		if m, exists := hash[mpn]; exists {
			res = max(res, num+m)
			if num > m {
				hash[mpn] = num
			}
		} else {
			hash[mpn] = num
		}
	}

	return res
}

func maxPosNum(num int) int {
	res := 0
	for num > 0 {
		res = max(res, num%10)
		num /= 10
	}

	return res
}

func main() {
	a := 1234864987
	fmt.Printf("maxPosNum(a): %v\n", maxPosNum(a))
}
