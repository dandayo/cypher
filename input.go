package main

import (

	"fmt"
	"bufio"
	"os"

)

func ChooseCypher() {
	
			fmt.Println("\n")
			fmt.Println("1. ROT13.")
			fmt.Println("2. Reverse.")
			fmt.Println("3. SomethingElse.")
			fmt.Println("\n")


}

func Input() string {
	fmt.Println("Select operation (1/2): ")

	var s string = ""
	var option string

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()

	s += scanner.Text()

	switch s {
		case "1" : 

			ChooseCypher()
			
		case "2" :

			ChooseCypher()

		default : 
			fmt.Println("Try again!")
	}
	
	return option

}