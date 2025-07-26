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
