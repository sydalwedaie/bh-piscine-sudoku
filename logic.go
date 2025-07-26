package piscine

import (
	"fmt"
	"strings"
)

func CheckLen(rows []string) bool {
	for _, v := range rows {
		if len(v) != 9 {
			return false
		}
	}
	return true
}

func CheckRow(rows []string) bool {
	isValid := true
	for _, row := range rows { // for each row
		for num := '1'; num <= '9'; num++ {
			count := 0
			for _, char := range row {
				if char == num {
					count++
				}
				if count > 1 {
					return false
				}
			}
			count = 0
		}
	}
	return isValid
}

func CheckCol(table [9][9]string) bool {
	isValid := true

	for colIdx := 0; colIdx < 9; colIdx++ { // for each col
		for num := '1'; num <= '9'; num++ {
			counter := 0
			for rowIdx := range table { // for each row
				cell := table[rowIdx][colIdx]
				if string(num) == cell {
					counter++
				}
				if counter > 1 {
					return false
				}
			}
			counter = 0
		}
	}
	return isValid
}

func CheckBox(table [9][9]string) bool {
	for vBox := 1; vBox < 4; vBox++ { // this var is gona be used as multiplier for the row index of each box
		for hBox := 1; hBox < 4; hBox++ { // this var is gona be used as multiplier for the col index of each box
			for num := '1'; num <= '9'; num++ {
				counter := 0
				for row := 1; row < 4; row++ {
					for col := 1; col < 4; col++ {
						if table[row*vBox][col*hBox] == string(num) {
							counter++
						}

						if counter > 1 {
							return false
						}
					}
				}
				counter = 0
			}
		}
	}
	return true
}

func PrintTable(table [9][9]string) {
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

func CreateTable(rows []string) [9][9]string {
	table := [9][9]string{}

	for i, row := range rows {
		for j, cell := range row {
			table[i][j] = string(cell)
		}
	}

	return table
}

func IsValidRow(table [9][9]string, rowNum int, n rune) bool {
	row := table[rowNum]
	for _, cell := range row {
		if len(cell) == 1 && cell == string(n) {
			return false
		}
	}
	return true
}

func IsValidCol(table [9][9]string, colNum int, n rune) bool {
	for _, row := range table {
		cell := row[colNum]
		if len(cell) == 1 && cell == string(n) {
			return false
		}
	}
	return true
}

func IsValidBox(table [9][9]string, rowNum, colNum int, n rune) bool {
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

func FillWithPossibleValues(table *[9][9]string) {
	for i, row := range *table {
		for j, cell := range row {
			if cell == "." {
				possibilities := "."
				for n := '1'; n <= '9'; n++ {
					if IsValidRow(*table, i, n) &&
						IsValidCol(*table, j, n) &&
						IsValidBox(*table, i, j, n) {
						possibilities += string(n)
					}
				}
				table[i][j] = possibilities
			}
		}
	}
}

func SolveRound(table *[9][9]string) bool {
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
						if IsValidRow(*table, i, n) &&
							IsValidCol(*table, j, n) &&
							IsValidBox(*table, i, j, n) {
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

func IsComplete(table [9][9]string) bool {
	for _, row := range table {
		for _, cell := range row {
			if len(cell) != 1 || cell == "." {
				return false
			}
		}
	}
	return true
}

func IsValid(table [9][9]string) bool {
	for _, row := range table {
		for _, cell := range row {
			if len(cell) == 1 && cell == "." {
				return false // Empty cell with no possibilities
			}
		}
	}
	return true
}

func CopyTable(table [9][9]string) [9][9]string {
	var copy [9][9]string
	for i := range table {
		for j := range table[i] {
			copy[i][j] = table[i][j]
		}
	}
	return copy
}

func Solve(table [9][9]string) ([9][9]string, bool) {
	workingTable := CopyTable(table)

	// Apply constraint propagation
	for {
		changed := SolveRound(&workingTable)
		if !changed {
			break
		}
		if !IsValid(workingTable) {
			return workingTable, false
		}
	}

	if IsComplete(workingTable) {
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
		attempt := CopyTable(workingTable)
		attempt[bestI][bestJ] = string(n)

		if result, solved := Solve(attempt); solved {
			return result, true
		}
	}

	return workingTable, false
}
