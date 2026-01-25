package main

import (

	"fmt"
	"bufio"
	"os"

)

func Input() string {
	fmt.Println("Select operation (1/2): ")
	fmt.Println("1. Encrypt.")
	fmt.Println("2. Decrypt.")

	var toEncrypt bool
	var encoding string = ""
	var Select string = ""
	var message string = ""

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()

	encoding += scanner.Text()

	switch encoding {
		case "1" : 

			toEncrypt = true
			
		case "2" :

			toEncrypt = false

		default : 
			fmt.Println("Try again!")
	}


	for encoding == "1" || encoding == "2" {
	
		fmt.Println("\n")
		fmt.Println("1. ROT13.")
		fmt.Println("2. Reverse.")
		fmt.Println("3. SomethingElse.")


	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	Select = scanner.Text()

		
		switch Select {
		case "1" : 
			if toEncrypt == true {
					fmt.Println("Enter your message:")
					scanner := bufio.NewScanner(os.Stdin)
					scanner.Scan()
					message += encrypt_rot13(scanner.Text())
					fmt.Println("\n")
			} else {
					fmt.Println("Decrypted message using reverse:")
					scanner := bufio.NewScanner(os.Stdin)
					scanner.Scan()
					message += decrypt_rot13(scanner.Text())
					fmt.Println("\n")
			}
		case "2" :
			if toEncrypt == true {
					scanner := bufio.NewScanner(os.Stdin)
					scanner.Scan()
					encrypt_reverse(scanner.Text())
			} else {
				 decrypt_reverse(message)
			}
		default : 
			fmt.Println("Try again!")
		}

		break

	}
	fmt.Println("Decrypted message using reverse:")
	fmt.Println(message)
	return message
}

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
