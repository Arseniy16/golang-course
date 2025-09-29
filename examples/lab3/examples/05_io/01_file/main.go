package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

var filename = "04_os_files_example.txt"

func main() {
	file, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0777)
	if err != nil && !os.IsExist(err) {
		log.Fatal(err)
	}

	b, err := io.ReadAll(file)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Fprintf(file, "hello from program\n")

	fmt.Printf("file data: %s\n", b)
}
