package main

import "fmt"

func minimumCost(cost1 int, cost2 int, costBoth int, need1 int, need2 int) int64 {
	var res int64 = 0

	minNeed := min(need1, need2)
	if minNeed*(cost1+cost2) >= minNeed*costBoth { // 这时候买 both 划算
		need1 -= minNeed
		need2 -= minNeed
		res += int64(minNeed * costBoth)
	}

	if need1 > 0 {
		if cost1 < costBoth {
			res += int64(cost1 * need1)
		} else {
			res += int64(costBoth * need1)
			need2 -= need1
		}
	}

	if need2 > 0 {
		if cost2 < costBoth {
			res += int64(cost2 * need2)
		} else {
			res += int64(costBoth * need2)
		}
	}

	return res
}

func main() {
	cost1 := 50
	cost2 := 55
	costBoth := 72
	need1 := 5
	need2 := 3

	fmt.Printf("minimumCost(cost1, cost2, costBoth, need1, need2): %v\n", minimumCost(cost1, cost2, costBoth, need1, need2))
}
