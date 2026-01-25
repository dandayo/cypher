package main

import (

	"fmt"
	"bufio"
	"os"
	"strings"

)


func getInput() string{
 	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	return input
}



func Input() string {
	fmt.Println("Select operation (1/2): ")
	fmt.Println("1. Encrypt.")
	fmt.Println("2. Decrypt.")

	var toEncrypt bool
	var message string

	isncrypt := getInput()
	fmt.Println(isncrypt)

	switch isncrypt {
		case "1" :

			toEncrypt = true

		case "2" :

			toEncrypt = false

		default :
			fmt.Println("Try again!")
	}



	for isncrypt == "1" || isncrypt == "2" {

		fmt.Println("\n")
		fmt.Println("1. ROT13")
		fmt.Println("2. Reverse")
		fmt.Println("3. Caesar")




	/*fmt.Printf("Enter your message here:")
	message := bufio.NewReader(os.Stdin)
	message.Read()*/

	way := getInput()

		switch way {
		case "1" :
			if toEncrypt == true {
					encrypt_rot13(getInput())
					fmt.Println("\n")
			} else {
				decrypt_rot13(getInput())
				fmt.Println("\n")
			}
		case "2" :
			if toEncrypt == true {
					scanner := bufio.NewScanner(os.Stdin)
					scanner.Scan()
					message += encrypt_reverse(scanner.Text())
					fmt.Println("\n")
			} else {
				 	scanner := bufio.NewScanner(os.Stdin)
					scanner.Scan()
					message += decrypt_reverse(scanner.Text())
					fmt.Println("\n")
			}

		/*case "3" :
			if toEncrypt == true {
					scanner := bufio.NewScanner(os.Stdin)
					scanner.Scan()
					message += encrypt_c(scanner.Text())
					fmt.Println("\n")
			} else {
				 	scanner := bufio.NewScanner(os.Stdin)
					scanner.Scan()
					message += decrypt_c(scanner.Text())
					fmt.Println("\n")
			} */

		default :
			fmt.Println("Try again!")
		}

		break

	}
	fmt.Println("Decrypted message using reverse:")
	fmt.Println(message)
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
		return result
}
