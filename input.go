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
		fmt.Println("\n")


	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()

	message += scanner.Text()

		switch message {
		case "1" : 
			if toEncrypt == true {
				encrypt_rot13(message)
			} else {
				decrypt_rot13(message)
			}
		case "2" :
			if toEncrypt == true {
				encrypt_reverse(message)
			} else {
				 decrypt_reverse(message)
			}
		default : 
			fmt.Println("Try again!")
		}

		break

	}

	return message
}