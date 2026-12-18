package main

import "fmt"

type Board struct {
	n    int
	data [][]string
}

func main() {
	var n int
	fmt.Print("Enter a number to define the grid size for n-Queen problem")
	fmt.Scanln(&n)
	fmt.Println("N is:", n)

	chess := createBoard(n)

	printBoard(chess)
}

// function for creating board
func createBoard(n int) Board {
	//creates a 2D slice to be used
	matrix := make([][]string, n)
	for i := range matrix {
		matrix[i] = make([]string, n)
	}

	return Board{n, matrix}
}

func printBoard(board Board) {
	for i, row := range board.data {
		for j, val := range row {
			fmt.Printf("board[%d][%d] = %s\n", i, j, val)
		}
	}
}
