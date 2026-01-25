package main

import (
	"fmt"
	"bufio"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println(encrypt_c("Hello world!"))
	fmt.Println(decrypt_c("Rovvy gybvn!")) }

func encrypt_c(s string) string {
	
	var result string
	var shift int
	
	// PIN creation
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter digit PIN to encrypt your message:")
	pinStr, _ := reader.ReadString('\n')
	pinStr = strings.TrimSpace(pinStr)
	
	pin, err := strconv.Atoi(pinStr)
	if err != nil {
		fmt.Println("PIN must be a number")
		return ""}
	
	// Defining the shift for the encryption	
	shift = pin % 25 + 1
	
	// Encryption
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

func decrypt_c(s string) string {
	
	var result string
	var shift int
	
	// Asking for PIN
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter digit PIN to decrypt your message:")
	pinStr, _ := reader.ReadString('\n')
	pinStr = strings.TrimSpace(pinStr)
	
	pin, err := strconv.Atoi(pinStr)
	if err != nil {
		fmt.Println("PIN must be a number")
		return ""}
	
	// Defining the shift for the encryption	
	shift = pin % 25 + 1
	
	// Decryption
	for _, r:= range s {
		
		if r >= 'a' && r <= 'z' {
			r = 'a' + (r - 'a' - rune(shift)+26)%26
		
		} else if r >= 'A' && r <= 'Z' {
			r = 'A' + (r - 'A' - rune(shift)+26)%26
		}
		
		result += string(r)
	}
		return result		
}
