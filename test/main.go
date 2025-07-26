package main

import (
	"fmt"
	"os"
	"strings"
)

func printTable(table [9][9]string) {
	for _, row := range table {
		for j, cell := range row {
			if len(cell) == 1 && cell != "." {
				fmt.Print(cell)
			} else {
				fmt.Print(".")
			}
			if j < 8 {
				fmt.Print(" ")
			}
		}
		fmt.Print("\n")
	}
}

func createTable(rows []string) [9][9]string {
	table := [9][9]string{}

	for i, row := range rows {
		for j, cell := range row {
			table[i][j] = string(cell)
		}
	}

	return table
}

func isValidRow(table [9][9]string, rowNum int, n rune) bool {
	row := table[rowNum]
	for _, cell := range row {
		if len(cell) == 1 && cell == string(n) {
			return false
		}
	}
	return true
}

func isValidCol(table [9][9]string, colNum int, n rune) bool {
	for _, row := range table {
		cell := row[colNum]
		if len(cell) == 1 && cell == string(n) {
			return false
		}
	}
	return true
}

func isValidBox(table [9][9]string, rowNum, colNum int, n rune) bool {
	rowStart := (rowNum / 3) * 3
	colStart := (colNum / 3) * 3

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			cell := table[rowStart+i][colStart+j]
			if len(cell) == 1 && cell == string(n) {
				return false
			}
		}
	}
	return true
}

func fillWithPossibleValues(table *[9][9]string) {
	for i, row := range *table {
		for j, cell := range row {
			if cell == "." {
				possibilities := "."
				for n := '1'; n <= '9'; n++ {
					if isValidRow(*table, i, n) &&
						isValidCol(*table, j, n) &&
						isValidBox(*table, i, j, n) {
						possibilities += string(n)
					}
				}
				table[i][j] = possibilities
			}
		}
	}
}

func solveRound(table *[9][9]string) bool {
	changed := false
	for i, row := range *table {
		for j, cell := range row {
			if strings.Contains(cell, ".") && len(cell) > 1 {
				if len(cell) == 2 {
					// Only one possibility left
					table[i][j] = string(cell[1])
					changed = true
				} else {
					// Filter possibilities based on current constraints
					newCell := "."
					for _, n := range cell[1:] {
						if isValidRow(*table, i, n) &&
							isValidCol(*table, j, n) &&
							isValidBox(*table, i, j, n) {
							newCell += string(n)
						}
					}
					if newCell != cell {
						changed = true
						table[i][j] = newCell
						// Check if we created an impossible situation
						if len(newCell) == 1 && newCell == "." {
							return false // Invalid state
						}
					}
				}
			}
		}
	}
	return changed
}

func isComplete(table [9][9]string) bool {
	for _, row := range table {
		for _, cell := range row {
			if len(cell) != 1 || cell == "." {
				return false
			}
		}
	}
	return true
}

func isValid(table [9][9]string) bool {
	for _, row := range table {
		for _, cell := range row {
			if len(cell) == 1 && cell == "." {
				return false // Empty cell with no possibilities
			}
		}
	}
	return true
}

func copyTable(table [9][9]string) [9][9]string {
	var copy [9][9]string
	for i := range table {
		for j := range table[i] {
			copy[i][j] = table[i][j]
		}
	}
	return copy
}

func solve(table [9][9]string) ([9][9]string, bool) {
	workingTable := copyTable(table)

	// Apply constraint propagation
	for {
		changed := solveRound(&workingTable)
		if !changed {
			break
		}
		if !isValid(workingTable) {
			return workingTable, false
		}
	}

	if isComplete(workingTable) {
		return workingTable, true
	}

	// Find cell with fewest possibilities for better performance
	minPossibilities := 10
	bestI, bestJ := -1, -1

	for i, row := range workingTable {
		for j, cell := range row {
			if strings.Contains(cell, ".") && len(cell) > 1 {
				if len(cell) < minPossibilities {
					minPossibilities = len(cell)
					bestI, bestJ = i, j
				}
			}
		}
	}

	if bestI == -1 {
		return workingTable, false // No valid moves
	}

	// Try each possibility for the best cell
	cell := workingTable[bestI][bestJ]
	for _, n := range cell[1:] {
		attempt := copyTable(workingTable)
		attempt[bestI][bestJ] = string(n)

		if result, solved := solve(attempt); solved {
			return result, true
		}
	}

	return workingTable, false
}

func main() {
	rows := os.Args[1:]
	table := createTable(rows)

	fmt.Println("Initial puzzle:")
	printTable(table)
	fmt.Println("----------------------------")

	// Fill with possibilities
	fillWithPossibleValues(&table)

	// Solve
	if result, solved := solve(table); solved {
		fmt.Println("Solved:")
		printTable(result)
	} else {
		fmt.Println("No solution found")
		fmt.Println("Final state:")
		printTable(table)
	}
}
