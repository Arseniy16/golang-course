package main

import (
	"errors"
	"fmt"
)

type Operator string

const (
	Plus           Operator = "+"
	Minus                   = "-"
	Multiplication          = "*"
	Division                = "/"
)

func main() {
	var (
		a, b, res float64
		operator  Operator
	)
	if _, err := fmt.Scan(&a, &operator, &b); err != nil {
		panic(err)
	}
	switch operator {
	case Plus:
		res = a + b
	case Minus:
		res = a - b
	case Multiplication:
		res = a * b
	case Division:
		if b == 0 {
			panic(errors.New("division by zero"))
		}
		res = a / b
	default:
		panic(errors.New("invalid operator"))
	}
	fmt.Printf("%f %s %f = %f\n", a, operator, b, res)
}
