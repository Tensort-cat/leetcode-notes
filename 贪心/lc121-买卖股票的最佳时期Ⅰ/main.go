package main

import "fmt"

func maxProfit(prices []int) int {
	res := 0
	minPrice := prices[0]
	for _, price := range prices {
		res = max(res, price-minPrice)
		minPrice = min(minPrice, price)
	}

	return res
}

func main() {
	prices := []int{7, 1, 5, 3, 6, 4}
	fmt.Printf("maxProfit(prices): %v\n", maxProfit(prices))
}
