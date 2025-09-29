package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args
	fmt.Println("args:", args)
	fmt.Println("args len:", len(args))
	fmt.Println("program name:", args[0])
}
