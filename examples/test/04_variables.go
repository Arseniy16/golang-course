package main

import (
	"fmt"
)

func main() {

	//var объявляет 1 или более переменных.
	var a string = "initial"
	fmt.Println(a)

	//Вы можете объявить несколько переменных за раз.
	var b, c int = 1, 2
	fmt.Println(b, c)

	//Go определит тип инициализированных переменных автоматически.
	var d = true
	fmt.Println(d)

	//Не инициализированные переменные имеют нулевое значение. Например нулевое значение для int это 0.
	var e int
	fmt.Println(e)

	//Синтаксис := это сокращение для объявления и инициализации переменной,
	//например в этом примере var f string = "short".
	f := "short"
	fmt.Println(f)

	//Массивы создаются с помощью []
	var ar [3]int
	for i := 0; i < len(ar); i++ {
		fmt.Println(i, ": ", ar[i])
	}

	//Слайсы - массивы с возможностью динамического расширения. Создаются с помощью make([]type, len)
	slice := make([]int, 3)
	slice[0], slice[1] = 4, 5

	fmt.Println(slice)
	// slice = append(slice, 4)
	// fmt.Println(len(slice))
}
