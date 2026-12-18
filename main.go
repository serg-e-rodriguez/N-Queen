package main

import (
	"fmt"
	"slices"
)

type Board struct {
	n    int
	data [][]string
}

func main() {
	var n int
	fmt.Print("Enter a number to define the grid size for n-Queen problem: ")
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
		matrix[i] = slices.Repeat([]string{"E"}, n)
	}

	return Board{n, matrix}
}

func printBoard(board Board) {
	for _, row := range board.data {
		fmt.Println(row)
	}
}
