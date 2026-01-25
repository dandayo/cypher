# Cypher Tool

## Description

Cypher Tool is a simple command-line application written in Go that allows users to encrypt and decrypt messages using different ciphers.
The tool interacts with the user through the terminal, validates input, and keeps non-alphabet characters unchanged.


## Usage

Run the program:

```bash  
go run main.go
```

### Example of usage

```
go run *go
Welcome to the Cypher Tool!

Select operation (1/2):
1. Encrypt
2. Decrypt
1

Select cypher (1/2/3):
1. ROT13
2. Reverse
3. Caesar
3

Enter the message:
Hello
Enter digit PIN to encrypt your message:
3
Decrypted message using reverse:
Lipps
```

## Supported Ciphers

### 1. ROT13
A classic Caesar cipher with a fixed shift of 13 characters.
Encryption and decryption work the same way.

Example:
```
Hello → Uryyb
```

### 2. Reverse Alphabet 
Each letter is replaced by its opposite in the alphabet.

Example:
```
a → z
b → y
A → Z
```

### 3. Caesar Cipher (PIN-based) 
The user provides a numeric PIN.
The PIN is converted into a shift value using:
```
shift = (PIN % 25) + 1
```
This ensures the shift is always between 1 and 25.
The same PIN must be used for decryption.
