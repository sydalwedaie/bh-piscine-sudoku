package main

import (
	"fmt"
	"os"

	"piscine"
)

func main() {
	rows := os.Args[1:]
	isValid := true
	isValid = piscine.CheckLen(rows)
	if !isValid {
		fmt.Println("Error")
		return
	}
	isValid = piscine.CheckRow(rows)
	if !isValid {
		fmt.Println("Error")
		return
	}
	table := piscine.CreateTable(rows)
	isValid = piscine.CheckCol(table)
	isValid = piscine.CheckBox(table)
	if !isValid {
		fmt.Println("Error")
		return
	}
	fmt.Println("Initial puzzle:")
	piscine.PrintTable(table)
	fmt.Println("----------------------------")

	// Fill with possibilities
	piscine.FillWithPossibleValues(&table)

	// Solve
	if result, solved := piscine.Solve(table); solved {
		fmt.Println("Solved:")
		piscine.PrintTable(result)
	} else {
		fmt.Println("No solution found")
		fmt.Println("Final state:")
		piscine.PrintTable(table)
	}
}

// valid
//go run test/main.go ".96.4...1" "1...6...4" "5.481.39." "..795..43" ".3..8...." "4.5.23.18" ".1.63..59" ".59.7.83." "..359...7" | cat -e

//invalid box
//go run test/main.go ".96.4...1" "1...6...4" "5.481.39." "..795..43" ".3..8...." "4.5.23.18" ".1.63.759" ".59.7.83." "..359...7" | cat -e
