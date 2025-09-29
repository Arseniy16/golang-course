package main

import (
	"fmt"
	"strings"
	"os"
	"bufio"
	"io"
	"errors"
)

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
		fmt.Printf("count: %d\n", len(strings.Fields(text)))
		


		// input := text.Replace(text.Join(os.Args[1:], ""), " ", "", -1)
		
		// input := strings.Replace(text, " ", "", -1)
		// fmt.Printf("new_text: %s\n", input)

		// str := strings.Split(text, " ")
		// fmt.Printf("str: %s", str)

		// err = parseInput(visitor, text)
		// if err != nil {
			// fmt.Fprintf(os.Stderr, "ERROR: %s\n", err)
		// }
	}

}


// 25-    3 -> 25-3
// 1  +  82 -> 1+82
// 23*   3 -> 23*3
// 2 2 * 3 -> 22*3

/*
TODO:
1) err if > than 3 parameters


*/

