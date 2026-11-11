package main

import "fmt"

func main() {
	s := "2f }"
	for i := 0; i < len(s); i++ {
		fmt.Println(s[i] - ' ')
	}
}
