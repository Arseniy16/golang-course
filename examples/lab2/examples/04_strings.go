package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func main() {
	str1 := "Hello, world\n"
	str2 := `Hello, world too`

	fmt.Println(str1[0], str1[7]) // "72 119" (‘H’ and ‘w’)
	fmt.Printf("%T", str1[0])     // uint8 -> byte

	fmt.Println(str2[0], str2[7])
	fmt.Printf("%T", str2[0])

	s := "上"
	fmt.Printf("len = %d\n", len(s)) //len = 3
	fmt.Println(s[0], s[1], s[2])    // "228 184 138"
	fmt.Printf("%T", s[0])           // uint8 -> byte

	fmt.Printf("Len(bytes) = %d\n", len(s)) //Функция len() возвращает количество байт которое занимает строка, а не количество символов.
	fmt.Printf("Len(runes) = %d\n", utf8.RuneCountInString(s))
	for _, val := range s {
		fmt.Printf("%T\n", val)
		fmt.Printf("%d", rune(val))
	}

	fmt.Println(
		// Содержится ли подстрока в строке
		strings.Contains("test", "es"),
		// результат: true

		// Кол-во подстрок в строке
		strings.Count("test", "t"),
		// результат: 2

		// Начинается ли строка с префикса
		strings.HasPrefix("test", "te"),
		// результат: true

		// Заканчивается ли строка суффиксом
		strings.HasSuffix("test", "st"),
		// результат: true

		// Возвращает начальный индекс подстроки в строке, а при отсутствии вхождения возвращает -1
		strings.Index("test", "e"),
		// результат: 1

		// объединяет массив строк через символ
		strings.Join([]string{"hello", "world"}, "-"),
		// результат: "hello-world"

		// Повторяет строку n раз подряд
		strings.Repeat("a", 5),
		// результат: "aaaaa"

		// Функция Replace заменяет любое вхождение old в вашей строке на new
		// Если значение n равно -1, то будут заменены все вхождения.
		// Общий вид: func Replace(s, old, new string, n int) string
		// Пример:
		strings.Replace("blanotblanot", "not", "***", -1),
		// результат: "bla***bla***"

		// Разбивает строку согласно разделителю
		strings.Split("a-b-c-d-e", "-"),
		// результат: []string{"a","b","c","d","e"}

		// Возвращает строку c нижним регистром
		strings.ToLower("TEST"),
		// результат: "test"

		// Возвращает строку c верхним регистром
		strings.ToUpper("test"),
		// результат: "TEST"

		// Возвращает строку с вырезанным набором
		strings.Trim("tetstet", "te"),
		// результат: s
	)

	// функции ниже принимают на вход тип rune

	// проверка символа на цифру
	fmt.Println(unicode.IsDigit('1')) // true
	// проверка символа на букву
	fmt.Println(unicode.IsLetter('a')) // true
	// проверка символа на нижний регистр
	fmt.Println(unicode.IsLower('A')) // false
	// проверка символа на верхний регистр
	fmt.Println(unicode.IsUpper('A')) // true
	// проверка символа на пробел
	// пробел это не только ' ', но и:
	//  '\t', '\n', '\v', '\f', '\r' - подробнее читайте в документации
	fmt.Println(unicode.IsSpace('\t')) // true

	// С помощью функции Is можно проверять на кастомный RangeTable:
	// например, проверка на латиницу:
	fmt.Println(unicode.Is(unicode.Latin, 'в')) // false

	// функции преобразований
	fmt.Println(string(unicode.ToLower('F'))) // f
	fmt.Println(string(unicode.ToUpper('f'))) // F

}
