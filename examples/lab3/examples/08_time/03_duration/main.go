package main

import (
	"fmt"
	"time"
)

func main() {
	duration := 2*time.Hour + 30*time.Minute
	fmt.Println("duration:", duration)

	startTime := time.Now()
	time.Sleep(100 * time.Millisecond)
	endTime := time.Now()
	elapsed := endTime.Sub(startTime)
	fmt.Println("delta:", elapsed)
}
