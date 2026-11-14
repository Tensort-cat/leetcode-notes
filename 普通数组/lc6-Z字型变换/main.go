package main

import "fmt"

func convert(s string, numRows int) string {
	carry := 1
	num := 1
	tag := map[int][]byte{}
	for i := range len(s) {
		tag[num] = append(tag[num], s[i])
		if num == numRows {
			carry = -1
			num--
		} else if num == 1 {
			carry = 1
			num++
		} else {
			num += carry
		}
	}

	res := ""
	for i := 1; i <= numRows; i++ {
		res += string(tag[i])
	}

	return res
}

func main() {
	s := "PAYPALISHIRING"
	numRows := 3

	fmt.Printf("convert(s, numRows): %v\n", convert(s, numRows))
}
