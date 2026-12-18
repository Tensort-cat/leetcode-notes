package main

func canMakeSubsequence(s string, t string) bool {
	if len(s) > len(t) {
		return false
	}

	// 记录 t 中字符的相对位置
	posMap := make(map[byte][]int)
	for i := range len(t) {
		posMap[t[i]] = append(posMap[t[i]], i)
	}

	return true
}

func main() {

}
