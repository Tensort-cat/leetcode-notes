package main

import "fmt"

func insert(intervals [][]int, newInterval []int) [][]int {

}

func main() {
	intervals := [][]int{{1, 3}, {6, 9}}
	newInterval := []int{2, 5}
	fmt.Printf("insert(intervals, newInterval): %v\n", insert(intervals, newInterval))
}
