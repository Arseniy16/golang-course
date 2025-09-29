package main

import (
	"log"
	"net/rpc"
)

type Args struct {
	A, B int
}

func main() {
	var reply int
	args := Args{
		A: 24,
		B: 3,
	}

	client, err := rpc.DialHTTP("tcp", "localhost:8080")
	if err != nil {
		panic(err)
	}

	err = client.Call("CalculatorServer.Calculate", args, &reply)
	if err != nil {
		panic(err)
	}

	log.Printf("response from rpc: %d", reply)
}
