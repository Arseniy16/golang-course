package main

import "fmt"

func main() {
	//целочисленные типы данных
	//работа с беззнаковыми целыми данными
	var i_uint uint8 = 1
	var i_uint_2 uint8 = 3
	//получение отрицательного числа приводит к переполнению
	fmt.Printf("res = %d, type = %T", i_uint-i_uint_2, i_uint-i_uint_2) //res = 254, type = uint8

	//работа со знаковыми целыми данными
	var i_int int8 = 1
	var i_int_2 int8 = 3
	fmt.Printf("res = %d, type = %T", i_int-i_int_2, i_int-i_int_2) //res = -2, type = int8

	//работа со числами с плавающей запятой
	const e = 2.71828
	// Очень малые и очень большие числа лучше записывать с использованием
	//научного формата, с буквой е или Е перед десятичной степенью
	const Avogadro = 6.02214129e23
	const Planck = 6.62606957e34
	f1 := .235
	f2 := 1.
	fmt.Printf("float = %8.3f\n", Planck)

	fmt.Printf("f1 = %f\n", f1)                // f1 = 0.235000
	fmt.Printf("f2 = %.2f\n", f2)              //f2 = 1.00
	fmt.Printf("e = %8.3f\n", e)               //e =    2.718
	fmt.Printf("Avogadro = %8.3e\n", Avogadro) //Avogadro = 6.022e+23
	fmt.Printf("Avogadro = %8.3E\n", Avogadro) //Avogadro = 6.022E+23
	fmt.Printf("Plank = %8.3F\n", Planck)      //Plank = 66260695699999998189665533439246336.000
	fmt.Printf("Plank = %g\n", Planck)         //Plank = 6.62606957e+34

	var f float32 = 16777216 // 1 << 24
	fmt.Println(f == f+1)    // "true"!

	//работа с комплексными числами
	var x complex128 = complex(1, 2) // 1+2i
	var y complex128 = 3 + 4i        //Обратите внимание на отсутствие знака *
	var m complex128 = x * y         // "(5+10i)"
	var s complex128 = complex128(x + y)
	fmt.Println(real(m)) // "5"
	fmt.Println(imag(m)) // "10"
	fmt.Println(s)

}
