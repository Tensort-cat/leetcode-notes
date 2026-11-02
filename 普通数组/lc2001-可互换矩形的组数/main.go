package main

func interchangeableRectangles(rectangles [][]int) int64 {
	var res int64 = 0

	hash := make(map[float64]int64)
	for _, rectangle := range rectangles {
		width, height := rectangle[0], rectangle[1]
		quotient := float64(width) / float64(height)
		hash[quotient]++
		res += hash[quotient] - 1
	}

	return res
}

func main() {

}
