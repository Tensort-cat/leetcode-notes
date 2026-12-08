package main

// 贪心, 只要比昨天贵就在买了卖
func maxProfit(prices []int) int {
	res := 0
	if len(prices) == 1 {
		return res
	}
	for i := 1; i < len(prices); i++ {
		res += max(0, prices[i]-prices[i-1])
	}

	return res
}
