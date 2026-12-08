package main

/*
给定一个整数数组，按照数组的元素
出现频率从高到低排序。如果两个元素的频
率相同，就按照元素的数值大小从小到大排
序，最后返回排序后前K个元素组成的数组
*/

import (
	"cmp"
	"container/heap"
	"fmt"
	"slices"
)

type pair struct {
	num  int
	freq int
}

func ans1(nums []int, k int) []int {
	cnt := make(map[int]int)
	for _, num := range nums {
		cnt[num]++
	}
	k = min(k, len(cnt))
	res := make([]int, k)

	pairs := []pair{}
	for k, v := range cnt {
		pairs = append(pairs, pair{
			num:  k,
			freq: v,
		})
	}

	slices.SortFunc(pairs, func(a, b pair) int {
		if a.freq != b.freq {
			return cmp.Compare(b.freq, a.freq)
		}
		return cmp.Compare(a.num, b.num)
	})

	for i := range k {
		res[i] = pairs[i].num
	}

	return res
}

// 维护 Top K 的“淘汰堆”：堆顶是当前前 K 名里最弱的元素（频率最小；同频时数值最大）
type minHeap []pair

func (h minHeap) Len() int { return len(h) }
func (h minHeap) Less(i, j int) bool {
	if h[i].freq != h[j].freq {
		return h[i].freq < h[j].freq // 频率小的在堆顶，优先被淘汰
	}
	return h[i].num > h[j].num // 易错点：同频时数值大的更差，放在堆顶优先被淘汰！
}
func (h minHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)   { *h = append(*h, x.(pair)) }
func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

// 判断候选元素 cur 是否比堆顶 top 更优
func better(cur, top pair) bool {
	if cur.freq != top.freq {
		return cur.freq > top.freq
	}
	return cur.num < top.num
}

func ans2(nums []int, k int) []int {
	if k <= 0 || len(nums) == 0 {
		return nil
	}

	cnt := make(map[int]int)
	for _, num := range nums {
		cnt[num]++
	}

	h := make(minHeap, 0, k)
	for val, freq := range cnt {
		cur := pair{num: val, freq: freq}
		if len(h) < k {
			heap.Push(&h, cur)
		} else if better(cur, h[0]) {
			// 直接替换堆顶并 Fix，比 Pop 再 Push 少一次堆调整
			h[0] = cur
			heap.Fix(&h, 0)
		}
	}

	// 依次弹出时是从“最差”到“最好”，倒序填入结果切片即可保证有序
	res := make([]int, len(h))
	for i := len(h) - 1; i >= 0; i-- {
		res[i] = heap.Pop(&h).(pair).num
	}
	return res
}

func main() {
	nums := []int{1, 2, 3, 4, 1, 1, 2, 2, 4, 4, 4, 4, 5, 6, 6, 6, 8, 8, 0}
	fmt.Printf("ans(nums, 7): %v\n", ans1(nums, 4))
}
