package main

import (
	//"bufio"
	"fmt"
	//"os"
	//"strconv"
	//"strings"
)
func generate_c(n int) int {
	var shift int
	shift = n % 26
	return shift
}
	


func encrypt_c(s string, shift int) string {
	
	var result string
	for _, r:= range s {
		
		if r >= 'a' && r <= 'z' {
			r = 'a' + (r - 'a' + rune(shift))%26
		
		} else if r >= 'A' && r <= 'Z' {
			r = 'A' + (r - 'A' + rune(shift))%26
		}
		
		result += string(r)
	}
		return result		
}

func main() {
	fmt.Println(encrypt_c("Hello world", 3))
}

