package main

import "fmt"

func main() {

	//создание массива
	//var а [3]int
	b := [3]int{1, 2, 3}
	var c [3]int = [3]int{1, 2}
	a := [...]int{1, 2, 9}
	var d [3]int = [3]int{1, 2}
	fmt.Println(d[2])

	//операции сравнения
	fmt.Println(a == b, a == c, b == c) // "true false false"

	mas1 := [3]string{`a`, `b`, `c`}
	mas2 := [3]string{`a`, `b`, `d`}
	fmt.Println(mas1 == mas2) // "false"

	//обход массива
	for i, v := range b {
		fmt.Printf("index = %d, value = %d\n", i, v)
	}

	for i := 0; i < len(b); i++ {
		fmt.Printf("value = %d\n", b[i])
	}

	//особенность работы с массивами
	x := [3]int{1, 2, 3}

	func(arr [3]int) {
		arr[0] = 7
		fmt.Println(arr) // выводит [7 2 3]
	}(a)

	fmt.Println(x) // выводит [1 2 3]

	func(arr *[3]int) {
		(*arr)[0] = 7
	}(&x)

	fmt.Println(x) // выводит [7 2 3]

}
