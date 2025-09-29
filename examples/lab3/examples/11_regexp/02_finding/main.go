package main

import (
	"fmt"
	"regexp"
)

func main() {
	re := regexp.MustCompile(`\d{2}-\d{2}-\d{4}`)
	text := "date of birth: 12-31-1990, 05-15-1985"
	matches := re.FindAllString(text, -1)
	fmt.Println(matches)
}
