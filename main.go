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
		fmt.Println("1.to run the library menu; \n2.to run the shape menu; \n3.to run the company menu; \n4.to run the bank menu; \n0.to exit")
		var input int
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
