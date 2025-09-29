package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Set TEST_RUNNER_PATH as '/bin'")
	if err := os.Setenv("TEST_RUNNER_PATH", "/bin"); err != nil {
		panic(err)
	}
	val := os.Getenv("TEST_RUNNER_PATH")
	fmt.Println("TEST_RUNNER_PATH is", val)

	val = os.Getenv("PWD")
	fmt.Println("PWD is", val)
}
