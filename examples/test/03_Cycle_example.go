package main

import "fmt"

func main() {

	//Классический цикл оператора for начальное значение/условие/постусловие.
	for i := 0; i < 4; i++ {
		fmt.Println(i)
	}

	//Самый базовый тип, с единственным условием. Аналог While из других языков (в Go только for).
	i := 1
	for i <= 3 {
		fmt.Println(i)
		i = i + 1
	}

	//for без условия будет работать до тех пор, пока вы не примените break или return внутри функции.
	for {
		fmt.Println("loop")
		break
	}
}
