package main

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

func encryptData() {
	key := make([]byte, 32)
	rand.Read(key)
	var plaintext string
	fmt.Println("Enter your plaintext: ")
	reader := bufio.NewReader(os.Stdin)
	plaintext, _ = reader.ReadString('\n')
	text := []byte(plaintext)
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err.Error())
	}
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		panic(err.Error())
	}
	nonce := make([]byte, aesgcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		panic(err.Error())
	}
	ciphertext := aesgcm.Seal(nil, nonce, text, nil)
	fmt.Printf("Here is your key: %x\n", key)
	fmt.Printf("Here is your ciphertext: %x\n", ciphertext)
	fmt.Printf("Here is your nonce: %x", nonce)
}

func decryptData() {
	var inputkey string
	var inputciphertext string
	var inputnonce string
	fmt.Println("Enter your key: ")
	fmt.Scanln(&inputkey)
	key, _ := hex.DecodeString(inputkey)
	fmt.Println("Enter the ciphertext: ")
	fmt.Scanln(&inputciphertext)
	ciphertext, _ := hex.DecodeString(inputciphertext)
	fmt.Println("Enter the nonce: ")
	fmt.Scanln(&inputnonce)
	nonce, _ := hex.DecodeString(inputnonce)
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err.Error())
	}
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		panic(err.Error())
	}
	plaintext, err := aesgcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		panic(err.Error())
	}
	fmt.Printf("\nThe message: %s", plaintext)
}

func main() {
	var choice string
	fmt.Println("--- Welcome to Variosity's Encryption/Decryption program ---")
	for choice != "Exit" {
		fmt.Println("\n/// Would you like to Encrypt[E] or Decrypt[D]? ///")
		fmt.Scanln(&choice)
		if choice == "Exit" {
			break
		}
		if choice == "E" {
			encryptData()
		} else if choice == "D" {
			decryptData()
		} else {
			fmt.Println("\nInvalid choice.")
		}
	}
}
