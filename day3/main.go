package main

import (
	"fmt"
	"math"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: ./program <file>")
		return
	}

	inputBytes, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	count := countRotatedSquares(string(inputBytes))

	fmt.Println(count)

}

func countRotatedSquares(input string) int {
	rows := strings.Split(input, "\n")
	if rows[len(rows)-1] == "" {
		rows = rows[:len(rows)-1]
	}

	type RowCol struct {
		Row int
		Col int
	}

	checkForSquare := func(a RowCol, b RowCol) bool {
		if b.Col <= a.Col {
			return false
		}
		rowDist := int(math.Abs(float64(a.Row - b.Row)))
		colDist := int(math.Abs(float64(a.Col - b.Col)))

		fmt.Println("CHECK", a, b, rowDist, colDist)

		newRowA := a.Row + colDist
		newRowB := b.Row + colDist
		newColALeft := a.Col - rowDist
		newColBLeft := b.Col - rowDist
		newColARight := a.Col + rowDist
		newColBRight := b.Col + rowDist

		if newRowA >= len(rows) || newRowB >= len(rows) || newRowA < 0 || newRowB < 0 {
			fmt.Println("row out of bounds")
			return false
		}

		spot1 := false
		spot2 := false
		if a.Col < b.Col {
			if newColALeft >= len(rows[0]) || newColALeft < 0 || newColBLeft >= len(rows[0]) || newColBLeft < 0 {
				fmt.Println("col out of bounds")
				return false
			}
			// A is left of B
			spot1 = rows[newRowA][newColALeft] == '#'
			spot2 = rows[newRowB][newColBLeft] == '#'
		} else {
			if newColARight >= len(rows[0]) || newColARight < 0 || newColBRight >= len(rows[0]) || newColBRight < 0 {
				fmt.Println("col out of bounds")
				return false
			}
			// A is right of B or in the same column as B
			spot1 = rows[newRowA][newColARight] == '#'
			spot2 = rows[newRowB][newColBRight] == '#'
		}

		if spot1 && spot2 {
			if a.Col < b.Col {
				fmt.Println("square at ", a, b, RowCol{newRowA, newColALeft}, RowCol{newRowB, newColBLeft})
			} else {
				fmt.Println("square at ", a, b, RowCol{newRowA, newColARight}, RowCol{newRowB, newColBRight})
			}
		}
		return spot1 && spot2
	}

	squares := 0
	for row := range rows {
		for col := range rows[row] {
			fmt.Println("Loop1", row, col)
			if rows[row][col] != '#' {
				continue
			}

			// Finish current row columns
			startCol := col + 1
			for offset := range rows[row][startCol:] {
				col2 := startCol + offset
				fmt.Println("ColFinish", row, col2)
				if rows[row][col2] != '#' {
					continue
				}
				if checkForSquare(RowCol{row, col}, RowCol{row, col2}) {
					squares++
				}
			}

			// Finish other rows
			startRow := row + 1
			for offset := range rows[startRow:] {
				row2 := startRow + offset
				for col2 := range rows[row2] {
					fmt.Println("RowFinish", row2, col2)
					if rows[row2][col2] != '#' {
						continue
					}
					if checkForSquare(RowCol{row, col}, RowCol{row2, col2}) {
						squares++
					}
				}
			}
		}
	}
	return squares
}

func countSquares(input string) int {
	rows := strings.Split(input, "\n")
	if rows[len(rows)-1] == "" {
		rows = rows[:len(rows)-1]
	}

	squares := 0
	for row := range rows {
		for col := range rows[row] {
			if rows[row][col] != '#' {
				continue
			}
			x := row + 1
			y := col + 1
			for x < len(rows) && y < len(rows[row]) {
				southTree := rows[x][col] == '#'
				eastTree := rows[row][y] == '#'
				southEastTree := rows[x][y] == '#'

				if southTree && eastTree && southEastTree {
					squares++
				}
				x++
				y++
			}
		}
	}

	return squares
}
