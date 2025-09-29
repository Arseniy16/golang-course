package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {
	res, err := http.Get("http://localhost:8080/calc?a=30&b=3")
	if err != nil {
		panic(err)
	}
	fmt.Println(res.StatusCode)
	data, err := io.ReadAll(res.Body)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))
}
