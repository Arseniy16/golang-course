package main

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"fmt"
)

func main() {
	pair, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}

	message := "Secret message for second"
	fmt.Println("source:", message)

	ciphertext, err := rsa.EncryptPKCS1v15(rand.Reader, &pair.PublicKey, []byte(message))
	if err != nil {
		panic(err)
	}
	encryptedMessage := base64.StdEncoding.EncodeToString(ciphertext)
	fmt.Println("encrypted:", encryptedMessage)

	decryptedCiphertext, err := base64.StdEncoding.DecodeString(encryptedMessage)
	if err != nil {
		panic(err)
	}
	decryptedMessage, err := rsa.DecryptPKCS1v15(rand.Reader, pair, decryptedCiphertext)
	if err != nil {
		panic(err)
	}

	fmt.Println("decrypted:", string(decryptedMessage))
}
