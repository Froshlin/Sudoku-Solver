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

func Solve(board *[9][9]int) bool {
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if board[row][col] == 0 {
				for num := 1; num <= 9; num++ {
					if IsSafe(*board, row, col, num) {
						board[row][col] = num

						if Solve(board) {
							return true
						}
						board[row][col] = 0
					}
				}
				return false
			}
		}
	}
	return true
}
