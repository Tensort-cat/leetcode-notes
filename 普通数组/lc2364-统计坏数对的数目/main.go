package main

// 移项+逆向思维
func countBadPairs(nums []int) int64 {
	var res, cnt int
	n := len(nums)
	hash := make(map[int]int)

	for i, num := range nums {
		hash[num-i]++
	}

	for _, c := range hash {
		cnt += c * (c - 1) / 2
	}
	res = n*(n-1)/2 - cnt

	return int64(res)
}

func main() {

}
