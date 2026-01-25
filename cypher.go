package main

import (

	"fmt"

)

func main() {
	fmt.Println("Welcome to the Cypher Tool!")
	toEncrypt, encodingType, message := getInput()
	fmt.Println(message)
}