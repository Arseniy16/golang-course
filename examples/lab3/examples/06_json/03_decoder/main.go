package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

var filepath = "input.json"

func main() {
	file, err := os.Open(filepath)
	if err != nil {
		panic(err)
	}
	decoder := json.NewDecoder(file)
	// fmt.Printf("decoded : %+v\n", decoder)
	
	var person Person
	if err := decoder.Decode(&person); err != nil {
		panic(err)
	}
	fmt.Printf("decoded person: %+v\n", person)
}
