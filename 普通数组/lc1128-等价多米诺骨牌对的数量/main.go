package main

func numEquivDominoPairs(dominoes [][]int) int {
	type pair struct {
		num1, num2 int
	}

	cnt := make(map[pair]int)
	for _, domino := range dominoes {
		p := pair{min(domino[0], domino[1]), max(domino[0], domino[1])}
		cnt[p]++
	}

	res := 0
	for _, val := range cnt {
		for i := val - 1; i > 0; i-- {
			res += i
		}
	}

	return res
}

func main() {
	dominoes := [][]int{{1, 2}, {2, 1}, {3, 4}, {5, 6}}
	result := numEquivDominoPairs(dominoes)
	println(result)
}
