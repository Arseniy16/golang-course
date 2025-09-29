package main

import (
	"fmt"
	"time"
)

func add(a int, b int) {
	time.Sleep(1 * time.Second)
	fmt.Println("Sum = ", a+b)
}

func sub(a int, b int) {
	time.Sleep(2 * time.Second)
	fmt.Println("Sub = ", a-b)
}

func main() {
	go add(5, 4)
	go sub(5, 4)
	time.Sleep(4 * time.Second)
}
