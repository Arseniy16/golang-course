package main

import (
	"fmt"
	"time"
)

func main() {
	dateStr := "31/7/2015"
	t, err := time.Parse("2/1/2006", dateStr)
	if err != nil {
		panic(err)
	}
	fmt.Println("date:", t)

	dateTimeStr := "31/7/2015 1:25 AM DST"
	t, err = time.Parse("2/1/2006 3:04 PM MST", dateTimeStr)
	if err != nil {
		panic(err)
	}
	fmt.Println("date and time with time zone:", t)
}
