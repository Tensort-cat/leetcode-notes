package main

import "fmt"

func removeDuplicates(nums []int) int {
	write, read := 0, 0

	for read < len(nums) {
		num := nums[read]
		start := read

		for read < len(nums) && nums[read] == num {
			read++
		}

		if read-start >= 2 {
			nums[write] = num
			nums[write+1] = num
			write += 2
		} else {
			nums[write] = num
			write++
		}

	}

	return write
}

func main() {
	nums := []int{0, 0, 1, 1, 1, 1, 2, 3, 3}
	fmt.Printf("removeDuplicates(nums): %v\n", removeDuplicates(nums))
}
