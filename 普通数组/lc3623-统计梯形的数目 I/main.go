package main

// y1 = y2, y3, y4 != y1
func countTrapezoids(points [][]int) int {
	mod := 1000000000 + 7
	res := 0
	hash := make(map[int]int)

	for _, point := range points {
		hash[point[1]]++
	}

	n := len(points)
	for _, cnt := range hash {
		if cnt >= 2 && n-cnt >= 2 {
			for i := 1; i < cnt; i++ {
				res += i
			}
			n -= 2
		}
	}

	return res % mod
}

func main() {

}
