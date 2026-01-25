package main

import (

	"fmt"
	"bufio"
	"os"
	"strings"
	"strconv"

)

func getInput() string{
 	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	return input
}

func toEncrypt() bool{
	fmt.Print("\nSelect operation (1/2): \n1. Encrypt\n2. Decrypt\n")
	var toEncrypt bool
	var mistake bool

	isncrypt := getInput()

	switch isncrypt {
		case "1" :
			toEncrypt = true
			mistake = false

		case "2" :
			toEncrypt = false
			mistake = false

		default :
			mistake = true
	}
	if mistake == true{
		fmt.Println("Try again!")
		getInput()
	}
	return toEncrypt
}


func encoding() string{

	var encoding string =""

	toEncrypt := toEncrypt()
	for toEncrypt == true || toEncrypt == false {

	fmt.Print("\n1. ROT13\n2. Reverse\n3. Caesar\n")

	way := getInput()

		switch way {
		case "1" :
			if toEncrypt == true {
				fmt.Println("\nEnter the message:")
				fmt.Println(encrypt_rot13(getInput()))
			} else {
				fmt.Println("\nEnter the message:")
				fmt.Println(decrypt_rot13(getInput()))

			}
		case "2" :
			if toEncrypt == true {
					fmt.Println("\nEnter the message:")
					fmt.Println(encrypt_reverse(getInput()))

			} else {
				fmt.Println("\nEnter the message:")
				fmt.Println(decrypt_reverse(getInput()))

			}
		case "3" :
			if toEncrypt == true {
					fmt.Println("\nEnter the message:")
					fmt.Println(encrypt_c(getInput()))
			} else {
					fmt.Println("\nEnter the message:")
					fmt.Println(decrypt_c(getInput()))

			}
		default :
			fmt.Println("\nTry again!")
		}
		break
	}
	return encoding
}


func Input() string {

	var message string
	encoding()

	return message
}

// Encryption / decryption functions:
func encrypt_rot13(s string) string {

	var result string
	for _, r:= range s {

		if r >= 'a' && r <= 'z' {
			r = 'a' + (r - 'a' + 13)%26

		} else if r >= 'A' && r <= 'Z' {
			r = 'A' + (r - 'A' + 13)%26
		}

		result += string(r)
	}
		fmt.Println("Decrypted message using reverse:")
		return result
}

func decrypt_rot13(s string) string {

	var result string
	for _, r:= range s {

		if r >= 'a' && r <= 'z' {
			r = 'a' + (r - 'a' + 13)%26

		} else if r >= 'A' && r <= 'Z' {
			r = 'A' + (r - 'A' + 13)%26
		}

		result += string(r)
	}
		fmt.Println("Decrypted message using reverse:")
		return result
}

func encrypt_reverse(s string) string {
	var message string

	for _, r:= range s {

		if r >= 'a' && r <= 'z' {
			r = ('z' - rune(r)) + 'a'

		} else if r >= 'A' && r <= 'Z' {
			r = ('Z' - rune(r)) + 'A'
		}

		message += string(r)
	}
		fmt.Println("Decrypted message using reverse:")
		return message
}

func decrypt_reverse(s string) string {
	var result string

	for _, r:= range s {

		if r >= 'a' && r <= 'z' {
			r = ('z' - rune(r)) + 'a'

		} else if r >= 'A' && r <= 'Z' {
			r = ('Z' - rune(r)) + 'A'
		}

		result += string(r)
	}
		fmt.Println("Decrypted message using reverse:")
		return result
}

func encrypt_c(s string) string {

	var result string
	var shift int

	// PIN creation
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter digit PIN to encrypt your message:\n")
	pinStr, _ := reader.ReadString('\n')
	pinStr = strings.TrimSpace(pinStr)

	pin, err := strconv.Atoi(pinStr)
	if err != nil {
		fmt.Println("PIN must be a number")
		return ""}

	// Defining the shift for the encryption
	shift = pin % 25 + 1
		fmt.Print(pin)
	fmt.Print(s)
	// Encryption
	for _, r:= range s {

		if r >= 'a' && r <= 'z' {
			r = 'a' + (r - 'a' + rune(shift))%26

		} else if r >= 'A' && r <= 'Z' {
			r = 'A' + (r - 'A' + rune(shift))%26
		}

		result += string(r)
	}
	fmt.Println("Decrypted message using reverse:")
		return result
}

func decrypt_c(s string) string {

	var result string
	var shift int

	// Asking for PIN
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter digit PIN to decrypt your message:\n")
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
	fmt.Println("Decrypted message using reverse:")
		return result
}
