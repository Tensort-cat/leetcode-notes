package main

import "fmt"

func gameOfLife(board [][]int) {
	dirs := [][]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}, {0, -1}, {-1, 0}}
	m := len(board)
	n := len(board[0])
	for i := range m {
		for j := range n {
			if board[i][j] == 0 { // 死的看能不能复活
				alive := 0
				for _, dir := range dirs {
					x, y := i+dir[0], j+dir[1]
					if x >= 0 && x < m && y >= 0 && y < n && (board[x][y] == 1 || board[x][y] == 3) {
						alive++
					}
				}
				if alive == 3 {
					board[i][j] = 2
				}
			} else { // 活的看能不能杀死
				alive := 0
				for _, dir := range dirs {
					x, y := i+dir[0], j+dir[1]
					if x >= 0 && x < m && y >= 0 && y < n && (board[x][y] == 1 || board[x][y] == 3) {
						alive++
					}
				}
				if alive < 2 || alive > 3 {
					board[i][j] = 3
				}
			}
		}
	}

	for i := range m {
		for j := range n {
			switch board[i][j] {
			case 2:
				board[i][j] = 1
			case 3:
				board[i][j] = 0
			}
		}
	}
}

func main() {
	board := [][]int{{1, 1}, {1, 0}}
	gameOfLife(board)
	fmt.Printf("board: %v\n", board)
}
