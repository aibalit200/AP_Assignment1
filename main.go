package main

import (
	"fmt"

	"github.com/aibalit200/AP_Assignment1/library"
)

func main() {
	for {
		fmt.Println("1.to run the library menu; 0.to exit")
		var input int
		fmt.Scanln(&input)
		switch input {
		case 1:
			library.LibraryMenu()
		case 0:
			fmt.Println("Exiting the program.")
			return
		default:
			fmt.Println("Invalid input")
		}

	}

}
