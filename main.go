package main

import (
	"fmt"

	"github.com/aibalit200/AP_Assignment1/bank"
	"github.com/aibalit200/AP_Assignment1/company"
	"github.com/aibalit200/AP_Assignment1/library"
	"github.com/aibalit200/AP_Assignment1/shapes"
)

func main() {
	for {
		fmt.Println("\nMain menu: \n1.Library; \n2.Shapes; \n3.Company; \n4.Bank; \n0.Exit.")
		var input int
		if _, err := fmt.Scanln(&input); err != nil {
			fmt.Println("Invalid input")
			var clear string
			fmt.Scanln(&clear)
			continue
		}
		fmt.Scanln(&input)
		switch input {
		case 1:
			library.LibraryMenu()
		case 2:
			shapes.ShapeMenu()
		case 3:
			company.CompanyMenu()
		case 4:
			bank.BankMenu()
		case 0:
			fmt.Println("Exiting the program.")
			return
		default:
			fmt.Println("Invalid input")
		}

	}

}
