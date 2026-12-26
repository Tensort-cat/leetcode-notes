package main

func partition(s string) [][]string {
	res := [][]string{}
	record := []string{}
	var dfs func(int)
	var isValid func(string) bool
	isValid = func(s string) bool {
		for i := 0; i < len(s)/2; i++ {
			if s[i] != s[len(s)-i-1] {
				return false
			}
		}

		return true
	}

	dfs = func(start int) {
		if start >= len(s) {
			tmp := make([]string, len(record))
			copy(tmp, record)
			res = append(res, tmp)
			return
		}

		for i := start; i < len(s); i++ {
			now := s[start : i+1]
			if !isValid(now) {
				continue
			}
			record = append(record, now)
			dfs(i + 1)
			record = record[:len(record)-1]
		}
	}

	dfs(0)
	return res
}

func main() {

}
