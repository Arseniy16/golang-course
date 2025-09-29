package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	cmd := exec.Command("./bin/calculator")
	cmd.Stdin = strings.NewReader("3 / 3")
	errFile, err := os.OpenFile("err.txt", os.O_CREATE|os.O_RDWR, 0777)
	if err != nil {
		panic(err)
	}
	defer errFile.Close()
	cmd.Stderr = errFile

	output, err := cmd.Output()
	if err != nil {
		panic(err)
	}
	fmt.Println(string(output))
}
