package main

import "fmt"

func isValidSudoku(board [][]byte) bool {
	// 检查行、检查列、检查九宫格
	visited := map[byte]struct{}{}

	for row := range 9 {
		for col := range 9 {
			if board[row][col] == '.' {
				continue
			}
			if _, exists := visited[board[row][col]]; exists {
				return false
			}
			visited[board[row][col]] = struct{}{}
		}
		visited = map[byte]struct{}{}
	}

	for col := range 9 {
		for row := range 9 {
			if board[row][col] == '.' {
				continue
			}
			if _, exists := visited[board[row][col]]; exists {
				return false
			}
			visited[board[row][col]] = struct{}{}
		}
		visited = map[byte]struct{}{}
	}

	for i := range 9 {
		startRow := i / 3 * 3
		startCol := (i * 3) % 9
		for j := range 3 {
			row := startRow + j
			for k := range 3 {
				col := startCol + k
				if board[row][col] == '.' {
					continue
				}
				if _, exists := visited[board[row][col]]; exists {
					return false
				}
				visited[board[row][col]] = struct{}{}
			}
		}
		visited = map[byte]struct{}{}
	}

	return true
}

func main() {
	board := [][]byte{{'5', '3', '.', '.', '7', '.', '.', '.', '.'}, {'6', '.', '.', '1', '9', '5', '.', '.', '.'}, {'.', '9', '8', '.', '.', '.', '.', '6', '.'}, {'8', '.', '.', '.', '6', '.', '.', '.', '3'}, {'4', '.', '.', '8', '.', '3', '.', '.', '1'}, {'7', '.', '.', '.', '2', '.', '.', '.', '6'}, {'.', '6', '.', '.', '.', '.', '2', '8', '.'}, {'.', '.', '.', '4', '1', '9', '.', '.', '5'}, {'.', '.', '.', '.', '8', '.', '.', '7', '9'}}
	fmt.Printf("isValidSudoku(board): %v\n", isValidSudoku(board))
}
