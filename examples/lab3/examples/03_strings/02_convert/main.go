package main

import (
	"log"
	"strconv"
)

func must[T any](val T, err error) T {
	if err != nil {
		panic(err)
	}
	return val
}

var str string

func main() {
	str = "10"
	valInt := must(strconv.Atoi(str))
	log.Printf("val: %v, type: %T", valInt, valInt)

	str = "10.3E10"
	valFloat := must(strconv.ParseFloat(str, 64))
	log.Printf("val: %v, type: %T", valFloat, valFloat)

	str = "False"
	valBool := must(strconv.ParseBool(str))
	log.Printf("val: %v, type: %T", valBool, valBool)

	str = strconv.Itoa(valInt)
	log.Printf("val: %v, type: %T", str, str)

	str = strconv.FormatFloat(valFloat, 'b', -1, 64)
	log.Printf("val: %v, type: %T", str, str)

	str = strconv.FormatBool(valBool)
	log.Printf("val: %v, type: %T", str, str)
}
