package main

import (
	"fmt"
	"strconv"
)

func compress(chars []byte) int {
	write, read := 0, 0

	for read < len(chars) {
		start := read
		ch := chars[read]

		for read < len(chars) && chars[read] == chars[start] {
			read++
		}

		chars[write] = ch
		write++
		cnt := read - start
		if cnt > 1 {
			for _, dig := range strconv.Itoa(cnt) {
				chars[write] = byte(dig)
				write++
			}
		}
	}

	return write
}

func main() {
	chars := []byte{'a', 'a', 'b', 'b', 'c', 'c', 'c'}
	fmt.Printf("compress(chars): %v\n", compress(chars))
}
