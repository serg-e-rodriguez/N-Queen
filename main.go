package main

import (
	"fmt"
	"math/rand"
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
	fmt.Printf("Heuristic Cost: %d \n", heuristic(chess, n))
}

// function for creating randomized board with "Empty" spaces and "Queen" Spaces
func createBoard(n int) Board {

	//creates a 2D slice to be used
	matrix := make([][]string, n)
	for i := range matrix {
		matrix[i] = slices.Repeat([]string{"E"}, n)
	}

	type Point struct {
		X, Y int
	}

	used := make([]Point, n)

	for i := 0; i < n; i++ {
		randomX := rand.Intn(n-0) + 0 //ensures I know the max-min + min
		randomY := rand.Intn(n-0) + 0

		if slices.Contains(used, Point{randomX, randomY}) {
			i--
			continue
		} else {
			used = append(used, Point{randomX, randomY})
		}

		matrix[randomX][randomY] = "Q"
	}

	return Board{n, matrix}
}

// need a heuristic to evaluate if our board is optimal
func heuristic(board Board, n int) int {
	curr := &board.data
	type Point struct {
		X, Y int
	}
	queens := make([]Point, n)
	i := 0
	for x, row := range *curr {
		for y := range row {
			if (*curr)[x][y] == "Q" {
				queens[i] = Point{x, y}
				i++
			}
		}
	}
	count := 0
	for i := 0; i < len(queens); i++ {
		for j := i + 1; j < len(queens); j++ {
			init := queens[i]
			next := queens[j]
			if init.X == next.X {
				count++
			}
			if init.Y == next.Y {
				count++
			}
			//logic for this https://www.geeksforgeeks.org/dsa/check-if-two-elements-of-a-matrix-are-on-the-same-diagonal-or-not/
			if init.X-init.Y == next.X-next.Y ||
				init.X+init.Y == next.X+next.Y {
				count++
			}
		}
	}
	return count
}

func printBoard(board Board) {
	for _, row := range board.data {
		fmt.Println(row)
	}
}
