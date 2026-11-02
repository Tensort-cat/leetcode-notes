package main

func countPairs(words []string) int64 {
	res := 0
	m := len(words[0])

	cnt := make(map[string]int)
	for _, word := range words {
		bWord := []byte(word)
		for bWord[0] != 'a' {
			for i := 0; i < m; i++ {
				bWord[i]++
				if bWord[i] == 'z'+1 {
					bWord[i] = 'a'
				}
			}
		}

		cnt[string(bWord)]++
	}

	for _, c := range cnt {
		res += c * (c - 1) / 2
	}

	return int64(res)
}

func main() {

}
