package main

import (

	"fmt"
	"bufio"
	"os"
	"strings"
	"strconv"

)

func main() {
	fmt.Print("Welcome to the Cypher Tool!")
	_, _, answer := getInput()
	 fmt.Println(answer)
}

func getInput() (toEncrypt bool, encodingType string, message string) {
	toEncrypt = getToEncrypt()
	encodingType = Message()
	message = encoding(toEncrypt, encodingType)
	return
}



func Input() string{
 	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	return input
}

func getToEncrypt() bool {
	return toEncrypt()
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

	fmt.Print("\nSelect cypher (1/2/3):\n1. ROT13\n2. Reverse\n3. Caesar\n")

	way := Input()

	if way == ""  {
		for  way == ""  {
			fmt.Print("Empty input.\nTry again!\n")
			fmt.Print("\nSelect cypher (1/2/3):\n1. ROT13\n2. Reverse\n3. Caesar\n")
			way = Input()
			if (way != "") {
				break
			}
		}
	} else {
		for  (way != "1"  && way != "2" && way != "3") {
			fmt.Print("Invalid input.\nTry again!\n")
			fmt.Print("\nSelect cypher (1/2/3):\n1. ROT13\n2. Reverse\n3. Caesar\n")
			way = Input()
		}
	}
	return way
}






func encoding(toEncrypt bool, way string) string{

 var answer string = ""

	switch way {

				case "1" :
					if toEncrypt == true {
						fmt.Println("\nEnter the message:")
						return encrypt_rot13(Input())
					} else {
						fmt.Println("\nEnter the message:")
						answer += decrypt_rot13(Input())

					}
				case "2" :
					if toEncrypt == true {
							fmt.Println("\nEnter the message:")
							answer += encrypt_reverse(Input())

					} else {
						fmt.Println("\nEnter the message:")
						answer += decrypt_reverse(Input())

					}
				case "3" :
					if toEncrypt == true {
							fmt.Println("\nEnter the message:")
							answer += encrypt_c(Input())
					} else {
							fmt.Println("\nEnter the message:")
							answer += decrypt_c(Input())
					}
				default :


}
	return answer
}



// Encryption / decryption functions:
func encrypt_rot13(s string) string {

	var result string
	for  s == ""  {
		fmt.Print("Empty input.\nTry again!\n")
		fmt.Print("\nEnter the message:\n")
		s = Input()
		if (s != "") {
			break
		}
	}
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
	for  s == ""  {
		fmt.Print("Empty input.\nTry again!\n")
		fmt.Print("\nEnter the message:\n")
		s = Input()
		if (s != "") {
			break
		}
	}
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
	for  s == ""  {
		fmt.Print("Empty input.\nTry again!\n")
		fmt.Print("\nEnter the message:\n")
		s = Input()
		if (s != "") {
			break
		}
	}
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
	for  s == ""  {
		fmt.Print("Empty input.\nTry again!\n")
		fmt.Print("\nEnter the message:\n")
		s = Input()
		if (s != "") {
			break
		}
	}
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
	var pin int
	var err error
	for  s == ""  {
		fmt.Print("Empty input.\nTry again!\n")
		fmt.Print("\nEnter the message:\n")
		s = Input()
		if (s != "") {
			break
		}
	}
	// PIN creation
	fmt.Print("\nEnter digit PIN to encrypt your message:\n")
	pinStr := Input()

	pin, err = strconv.Atoi(pinStr)
	for err != nil {
		fmt.Println("\nPIN must be a number")
		fmt.Print("\nEnter digit PIN to decrypt your message:\n")
		pinStr := Input()
		pin, err = strconv.Atoi(pinStr)
	}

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
	fmt.Println("\nDecrypted message using Caesar:")
		return result
}

func decrypt_c(s string) string {

	var result string
	var shift int
	var pin int
	var err error
	for  s == ""  {
		fmt.Print("Empty input.\nTry again!\n")
		fmt.Print("\nEnter the message:\n")
		s = Input()
		if (s != "") {
			break
		}
	}
	// Asking for PIN
	fmt.Print("\nEnter digit PIN to decrypt your message:\n")
	pinStr := Input()

	pin, err = strconv.Atoi(pinStr)
	for err != nil {
		fmt.Println("\nPIN must be a number")
		fmt.Print("\nEnter digit PIN to decrypt your message:\n")
		pinStr = Input()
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
ring(r)
	}

	fmt.Println("\nDecrypted message using Caesar:")
	return result
}
