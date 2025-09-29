package main

import "fmt"

func main() {
	var a []int
	var b []int = []int{1, 2, 3}
	c := []int{1, 2, 3}
	d := []int{1: 12}

	fmt.Println(a) // []
	fmt.Println(b) // [1 2 3]
	fmt.Println(c) // [1 2 3]
	fmt.Println(d) // [0 12]

	a2 := make([]int, 10, 10)
	fmt.Println(a2) // [0 0 0 0 0 0 0 0 0 0]
	a3 := make([]int, 10)
	fmt.Println(a3) // [0 0 0 0 0 0 0 0 0 0]
	a4 := make([]int, 0)
	fmt.Println(a4) // []

	arr := []int{1, 2, 3, 4, 5, 6, 7, 8}
	slice1 := arr[3:]
	fmt.Println(slice1)
	slice2 := arr[3:5]
	fmt.Println(slice2)
	slice2 = append(slice2, 10)

	fmt.Println(arr)
	fmt.Println(slice1)
	fmt.Println(slice2)

	a = []int{1, 2, 3, 4, 5, 6, 7}
	a = append(a[0:2], a[3:]...)
	fmt.Println(a) // [1 2 4 5 6 7]
}
