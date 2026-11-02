package main

import "math"

func minimumCardPickup(cards []int) int {
	res := math.MaxInt
	hash := make(map[int]int)

	for i, card := range cards {
		if index, exists := hash[card]; exists {
			res = min(res, i-index+1)
		}
		hash[card] = i
	}

	if res == math.MaxInt {
		return -1
	}
	return res
}

func main() {

}
