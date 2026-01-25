package main

import (

	"fmt"
	"bufio"
	"os"
	"strings"
	"strconv"

)

func Input() string{
 	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	return input
}

func toEncrypt() bool{
	fmt.Print("\nSelect operation (1/2): \n1. Encrypt\n2. Decrypt\n")

	var toEncrypt bool

	isncrypt := Input()

	if isncrypt == "" {
		for  isncrypt == ""  {
			fmt.Print("Empty input.\nTry again!\n")
			fmt.Print("\nSelect operation (1/2): \n1. Encrypt\n2. Decrypt\n")
			isncrypt = Input()
			if (isncrypt != "") {
				break
			}
		}
	} else {

		switch isncrypt {
			case "1" :
				toEncrypt = true

			case "2" :
				toEncrypt = false
			default :
				for  (isncrypt != "1"  && isncrypt != "2") {
					fmt.Print("Invalid input.\nTry again!\n")
					fmt.Print("\nSelect operation (1/2): \n1. Encrypt\n2. Decrypt\n")
					isncrypt = Input()
					if (isncrypt == "1" || isncrypt == "2") {
						break
					}
				}
		}
	}

	return toEncrypt
}




func Message() string {
	var message string = ""
	fmt.Print("\nSelect cypher (1/2/3):\n1. ROT13\n2. Reverse\n3. Caesar\n")

	way := Input()
	toEncrypt := toEncrypt()

	if way == ""  {
			fmt.Println("Empty input.\nTry again!")
			Input()
	} else if (way == "1" || way == "2" || way == "3"){
			encoding(toEncrypt, way)
	} else {
		for  (way != "1"  && way != "2") {
			fmt.Print("Invalid input.\nTry again!\n")
			fmt.Print("\nSelect operation (1/2): \n1. Encrypt\n2. Decrypt\n")
			way = Input()
			if (way == "1" || way == "2" || way == "3" ) {
				encoding(toEncrypt, way)
			}
		}
	}
	return message
}







func encoding(toEncrypt bool, way string) string{


	switch way {
				case "1" :
					if toEncrypt == true {
						fmt.Println("\nEnter the message:")
						fmt.Println(encrypt_rot13(Input()))
					} else {
						fmt.Println("\nEnter the message:")
						fmt.Println(decrypt_rot13(Input()))

					}
				case "2" :
					if toEncrypt == true {
							fmt.Println("\nEnter the message:")
							fmt.Println(encrypt_reverse(Input()))

					} else {
						fmt.Println("\nEnter the message:")
						fmt.Println(decrypt_reverse(Input()))

					}
				case "3" :
					if toEncrypt == true {
							fmt.Println("\nEnter the message:")
							fmt.Println(encrypt_c(Input()))
					} else {
							fmt.Println("\nEnter the message:")
							fmt.Println(decrypt_c(Input()))

				}
}
	fmt.Println(way)
	return way
}




func getInput() ( string, bool ){
	var message string

	encoding(toEncrypt())
	Message()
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

		fmt.Println("\nDecrypted message using reverse:")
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
		fmt.Println("\nDecrypted message using reverse:")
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
		fmt.Println("\nDecrypted message using reverse:")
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
		fmt.Println("\nDecrypted message using reverse:")
		return result
}

func encrypt_c(s string) string {

	var result string
	var shift int

	// PIN creation
	fmt.Print("\nEnter digit PIN to encrypt your message:\n")
	pinStr := getInput()

	pin, err = strconv.Atoi(pinStr)
	for err != nil {
		fmt.Println("\nPIN must be a number")
		fmt.Print("\nEnter digit PIN to decrypt your message:\n")
		pinStr = getInput()
		pin, err = strconv.Atoi(pinStr)
	}

	// Defining the shift for the encryption
	shift = pin % 25 + 1
<<<<<<< HEAD

=======

>>>>>>> 65e5648 (Update functions)
	// Encryption
	for _, r:= range s {

		if r >= 'a' && r <= 'z' {
			r = 'a' + (r - 'a' + rune(shift))%26

		} else if r >= 'A' && r <= 'Z' {
			r = 'A' + (r - 'A' + rune(shift))%26
		}

		result += string(r)
	}
	fmt.Println("\nDecrypted message using Caesar:")
		return result
}

func decrypt_c(s string) string {

	var result string
	var shift int
	var pin int
	var err error

	// Asking for PIN
	fmt.Print("\nEnter digit PIN to decrypt your message:\n")
	pinStr := getInput()

	pin, err = strconv.Atoi(pinStr)
	for err != nil {
		fmt.Println("\nPIN must be a number")
		fmt.Print("\nEnter digit PIN to decrypt your message:\n")
		pinStr = getInput()
		pin, err = strconv.Atoi(pinStr)
	}

	// Defining the shift for the encryption
	shift = pin % 25 + 1

	// Decryption
	for _, r := range s {

		if r >= 'a' && r <= 'z' {
			r = 'a' + (r-'a'-rune(shift)+26)%26

		} else if r >= 'A' && r <= 'Z' {
			r = 'A' + (r-'A'-rune(shift)+26)%26
		}

		result += string(r)
	}

	fmt.Println("\nDecrypted message using Caesar:")
	return result
}
