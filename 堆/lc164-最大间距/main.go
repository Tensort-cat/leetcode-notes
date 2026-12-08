package main

import (
	"math"
	"slices"
)

func maximumGap(nums []int) (ans int) {
	m := slices.Min(nums)
	M := slices.Max(nums)
	if M-m <= 1 {
		return M - m
	}

	n := len(nums)
	d := (M - m + n - 2) / (n - 1) // 答案至少是 d
	type pair struct{ min, max int }
	buckets := make([]pair, (M-m)/d+1)
	for i := range buckets {
		buckets[i] = pair{math.MaxInt, math.MinInt}
	}
	for _, x := range nums {
		b := &buckets[(x-m)/d]
		b.min = min(b.min, x) // 维护桶内元素的最小值和最大值
		b.max = max(b.max, x)
	}

	preMax := math.MaxInt
	for _, b := range buckets {
		if b.min != math.MaxInt { // 非空桶
			// 桶内最小值，减去上一个非空桶的最大值
			ans = max(ans, b.min-preMax)
			preMax = b.max
		}
	}
	return
}

func main() {

}
