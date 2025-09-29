package main

import (
	"errors"
	"net"
	"net/http"
	"net/rpc"
)

type Args struct {
	A, B int
}

type CalculatorServer int

func (t *CalculatorServer) Calculate(args *Args, res *int) error {
	if args.B == 0 {
		return errors.New("division by zero")
	}
	*res = args.A / args.B
	return nil
}

func main() {
	timeserver := new(CalculatorServer)
	rpc.Register(timeserver)
	rpc.HandleHTTP()

	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	if err := http.Serve(listener, nil); err != nil {
		panic(err)
	}
}
