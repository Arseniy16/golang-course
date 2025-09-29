package main

import (
	"encoding/json"
	"os"
)

type Book struct {
	Title  string `json:"title"`
	Author string `json:"author"`
}

var filepath = "output.json"

func main() {
	file, err := os.OpenFile(filepath, os.O_RDWR|os.O_CREATE, 0777)
	if err != nil {
		panic(err)
	}
	book := Book{Title: "Golang Basics", Author: "Jane Doe"}
	encoder := json.NewEncoder(file)
	if err := encoder.Encode(book); err != nil {
		panic(err)
	}
}
