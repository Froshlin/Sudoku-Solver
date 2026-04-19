package main

func IsSafe(board [9][9]int, row, col, num int) bool {
	for i := 0; i < 9; i++ {
		if board[row][i] == num || board[col][i] == num {
			return false
		}
	}

	startRow := (row / 3) * 3
	startcol := (col / 3) * 3

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[startRow+i][startcol+j] == num {
				return false
			}
		}
	}
	return true
}
