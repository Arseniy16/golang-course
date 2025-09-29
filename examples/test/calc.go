package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	// "io"
)

func parseArgs(c []string) (float64, float64, error) {
	num1, err := strconv.ParseFloat(c[0], 64)
	if err != nil {
		return 0.0, 0.0, err
	}
	num2, err := strconv.ParseFloat(c[2], 64)
	if err != nil {
		return 0.0, 0.0, err
	}
	return num1, num2, nil
}

// func processStack(e []string) (float64, error) {
// 	result := 0.0
// 	fmt.Printf("str: %s\n", e)
// 	for _, v := range e {
// 		c := strings.Split(v, " ")

// 		fmt.Printf("%q\n", c)
// 		if len(c)-1 < 2 {
// 			return 0.0, errors.New("error: some arguments are not supplied")
// 		}
// 		num1, num2, err := parseArgs(c)
// 		if err != nil {
// 			return 0.0, err
// 		}
// 		switch c[1] {
// 		case "*":
// 			result = num1 * num2
// 		case "/":
// 			if num2 == 0.0 {
// 				return 0.0, errors.New("error: you tried to divide by zero.")
// 			}
// 			result = num1 / num2
// 		case "+":
// 			result = num1 + num2
// 		case "-":
// 			result = num1 - num2
// 		}
// 	}
// 	return result, nil
// }

// func main() {
// 	var expressions []string
// 	for {
// 		scanner := bufio.NewScanner(os.Stdin)
// 		fmt.Print("gocalc>")
// 		for scanner.Scan() {

// 			expressions = append(expressions, scanner.Text())
// 			fmt.Printf("expr: %s, t: %T\n", expressions, expressions)
// 			res, err := processStack(expressions)
// 			if err != nil {
// 				fmt.Println(err)
// 			} else {
// 				fmt.Println(res)
// 			}
// 			fmt.Print("gocalc>")
// 		}
// 	}
// }

func main() {
	for {
		reader := bufio.NewReader(os.Stdin)
		fmt.Print(">> ")
		text, err := reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				fmt.Println("")
				os.Exit(0)
			}
			fmt.Fprintf(os.Stderr, "ERROR: %s\n", err)
			os.Exit(1)
		}
		fmt.Printf("text: %s\n", text)
		// str := strings.Split(text, " ")
		// fmt.Printf("str: %s", str)

		// err = parseInput(visitor, text)
		// if err != nil {
			// fmt.Fprintf(os.Stderr, "ERROR: %s\n", err)
		// }
	}

}

