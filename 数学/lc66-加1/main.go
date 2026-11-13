package main

func plusOne(digits []int) []int {
	carry := 1
	for i := len(digits) - 1; i >= 0; i-- {
		sum := digits[i] + carry
		if sum > 9 {
			carry = 1
			digits[i] = sum - 10
		} else {
			carry = 0
			digits[i] = sum
		}
	}

	if carry == 1 {
		digits = append([]int{1}, digits...)
	}

	return digits
}

func main() {

}
