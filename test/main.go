package main

import (
	"fmt"
	"os"
	"piscine"
)

func main() {
	rows := os.Args[1:]
	if len(rows) < 9 {
		fmt.Println("Error")
		return
	}

	if !piscine.CheckLen(rows) {
		fmt.Println("Error")
		return
	}
	if !piscine.CheckRow(rows) {
		fmt.Println("Error")
		return
	}

	table := piscine.CreateTable(rows)

	if !piscine.CheckCol(table) {
		return
	}
	if !piscine.CheckBox(table) {
		fmt.Println("Error")
		return
	}

	// fmt.Println("Initial puzzle:")
	// piscine.PrintTable(table)
	// fmt.Println("----------------------------")

	// Fill with possibilities
	piscine.FillWithPossibleValues(&table)

	// Solve
	if result, solved := piscine.Solve(table); solved {
		// fmt.Println("Solved:")
		piscine.PrintTable(result)
	} else {
		fmt.Println("No solution found")
		piscine.PrintTable(table)
	}
}
