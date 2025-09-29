/*
package main

import (
    "fmt"
)

func main() {

    var operator string
    fmt.Println("Enter operator: +, -, *, /")
    fmt.Scan(&operator)

    var num1, num2 float64
    fmt.Println("Enter two numbers:")
    fmt.Scan(&num1, &num2)

    switch operator {
    case "+":
        temp := num1 + num2
        fmt.Printf("res=%v, type=%T\n", temp, temp)
        // fmt.Println(num1 + num2)
    case "-":
        fmt.Println(num1 - num2)
    case "*":
        fmt.Println(num1 * num2)
    case "/":
        fmt.Println(num1 / num2)
    default:
        fmt.Println("Invalid operator")
    }
    

}
*/

package main

import (
    "bufio"
    "fmt"
    "os"
)

func main() {

// Read a line from stdin.
scanner := bufio.NewScanner(os.Stdin)

for scanner.Scan() {
    line := scanner.Text()
    fmt.Println(line)

    //Separate the string based on operator and operands

    // Push all of the characters onto the stack.
    // s := stack.New()
    // for i := 0; i < len(line); i++ {
    //     if err := s.Push(line[i]); err != nil {
    //         panic("Push failed")
    //     }
    }
}