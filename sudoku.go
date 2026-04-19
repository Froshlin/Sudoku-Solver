package main

import (
	"os"

	"github.com/01-edu/z01"
)

// This function checks if it's safe to place a number. It takes in the board which is 9x9 grid, the row, column and the number we are meant to place.
func isSafe(board [9][9]int, row, col, num int) bool {

	// So we create a loop statement that iterates through the row and column on the board to check if the number already exists in the same row or column on the baord. If it does, we return false.
	for i := 0; i < 9; i++ {
		if board[row][i] == num || board[i][col] == num {
			return false
		}
	}

	//We declare variables and assign them the value of the starting row and column of the 3x3 subgrid that contains the cell we are trying to fill.
	startRow := (row / 3) * 3
	startCol := (col / 3) * 3

	// We create nested loop statements that iterate through the 3x3 subgrid to check if the number already exists in that subgrid. If it does, we return false.
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[startRow+i][startCol+j] == num {
				return false
			}
		}
	}
	// Then if the number does not exist in the same row, column and 3x3 subgrid, we return true.
	return true
}

// So this function tries to solve the puzzle by backtracking it. Meaning Try a number, if it fails undo it and try another. The function takes a pointer to 9x9 grid to get the actual row and column of the board y
func solve(board *[9][9]int) bool {
	// We create a nested loop statement that scans the entire board row by row and column by column to find an empty cell.
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {

			// After we looped through and found the empty cell which is represented by 0.
			if board[row][col] == 0 {

				// We now create another loop statement that iterates through the numbers 1 to 9 and checks if it's safe to place the number in the empty cell using the isSafe function. If it is safe, we place the number in the cell.
				for num := 1; num <= 9; num++ {
					// Then we check if it's safe to place the number in the cell using the isSafe function. In which we pass pointer to the board to get the actual board and not a copy of it, the row, column and the number we are trying to place.
					if isSafe(*board, row, col, num) {
						board[row][col] = num

						// So we made use of recursive function i.e a function that calls itself. What this really does is that it should continue to solve every empty cell on the board. If it successfully solves the board, it returns true.
						if solve(board) {
							return true
						}

						// If it fails to solve the board, we undo the current cell by resetting it to 0 and try the next number which is known as Backtracking.
						board[row][col] = 0
					}
				}

				// If no number from 1 to 9 can be placed in the current empty cell return false which triggers the backtracking.
				return false
			}
		}
	}
	return true
}

func printBoard(board [9][9]int) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			z01.PrintRune(rune(board[i][j] + '0'))
			if j != 8 {
				z01.PrintRune(' ')
			}
		}
		z01.PrintRune('\n')
	}
}

func main() {
	args := os.Args[1:]

	if len(args) != 9 {
		for _, c := range "Error" {
			z01.PrintRune(c)
		}
		z01.PrintRune('\n')
		return
	}

	for i := 0; i < 9; i++ {
		if len(args[i]) != 9 {
			for _, c := range "Error" {
				z01.PrintRune(c)
			}
			z01.PrintRune('\n')
			return
		}
	}

	var board [9][9]int

	// fill board
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if args[i][j] == '.' {
				board[i][j] = 0
			} else {
				board[i][j] = int(args[i][j] - '0')
			}
		}
	}

	if solve(&board) {
		printBoard(board)
	} else {
		for _, c := range "Error" {
			z01.PrintRune(c)
		}
		z01.PrintRune('\n')
	}
}
