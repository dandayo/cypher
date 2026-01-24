package main

import (

	"fmt"
	"bufio"
	"os"

)

func main() {

	var s string = ""  
	scanner:= bufio.NewScanner(os.Stdin)

	s+= scanner.Text()

	fmt.Println(s)
}