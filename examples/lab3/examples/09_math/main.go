package main

import (
	"fmt"
	"math"
)

func main() {
	x := -5.5
	absX := math.Abs(x)
	fmt.Printf("absolute value of %.2f: %.2f\n", x, absX)

	y := 7.8
	ceilY := math.Ceil(y)
	fmt.Printf("rounded up %.2f: %.2f\n", y, ceilY)

	base := 2.0
	exponent := 3.0
	power := math.Pow(base, exponent)
	fmt.Printf("%.2f raised to the power of %.2f: %.2f\n", base, exponent, power)
}
