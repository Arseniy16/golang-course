package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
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

	hashed := sha256.Sum256([]byte(message))
	signature, err := rsa.SignPKCS1v15(rand.Reader, pair, crypto.SHA256, hashed[:])
	if err != nil {
		panic(err)
	}
	signMessage := base64.StdEncoding.EncodeToString(signature)
	fmt.Println("sign:", signMessage)

	decodedSignature, err := base64.StdEncoding.DecodeString(signMessage)
	if err != nil {
		panic(err)
	}
	fmt.Println("decoded:", string(decodedSignature))

	if err := rsa.VerifyPKCS1v15(&pair.PublicKey, crypto.SHA256, hashed[:], decodedSignature); err != nil {
		panic(err)
	}
	fmt.Println("validated!")
}
