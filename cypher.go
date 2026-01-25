package main

import (

	"fmt"

)

func main() {
	fmt.Println("Welcome to the Cypher Tool!")
	_, _, message := getInput()
	fmt.Println(message)
}