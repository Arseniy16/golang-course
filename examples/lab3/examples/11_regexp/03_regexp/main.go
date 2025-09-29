package main

import (
	"fmt"
	"regexp"
)

func main() {
	re := regexp.MustCompile(`\bconding\b`)
	message := "i love conding."
	fmt.Println(message)
	message = re.ReplaceAllString(message, "Golang")
	fmt.Println(message)
}
