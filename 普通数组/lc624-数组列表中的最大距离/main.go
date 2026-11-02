package main

func maxDistance(arrays [][]int) int {
	record := [2]int{arrays[0][0], arrays[0][len(arrays[0])-1]}
	res := 0
	var abs func(x int) int
	abs = func(x int) int {
		if x < 0 {
			return -x
		}

		return x
	}
	for i := 1; i < len(arrays); i++ {
		first := arrays[i][0]
		last := arrays[i][len(arrays[i])-1]
		res = max(res, abs(last-record[0]), abs(first-record[1]))
		record[0] = min(record[0], first) // 更新最小值
		record[1] = max(record[1], last)  // 更新最大值
	}

	return res
}
