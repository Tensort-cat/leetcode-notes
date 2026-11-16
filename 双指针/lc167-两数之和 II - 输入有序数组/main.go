package main

func twoSum(numbers []int, target int) []int {
	n := len(numbers)
	res := []int{}

	for i := 0; i < n-1; i++ {
		need := target - numbers[i]
		for j := i + 1; j < n; j++ {
			if numbers[j] > need {
				break
			}
			if numbers[j] == need {
				res = append(res, i+1, j+1)
				return res
			}
		}
	}

	return res
}

func main() {

}
