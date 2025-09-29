package main

import (
	"encoding/json"
	"fmt"
	"os"
)

var filename = "example.json"

func main() {
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}
	var filter MultiFilter
	if err := json.NewDecoder(file).Decode(&filter); err != nil {
		panic(err)
	}

	fmt.Printf("Filter result: %+v\n", filter)
}
