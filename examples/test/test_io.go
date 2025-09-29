package main

import (
    "bufio"
    "fmt"
    "os"
)

// func main() {
//     // file, err := os.Open("file.txt")
//     // if err != nil {
//     //     fmt.Println(err)
//     //     return
//     // }
//     // defer file.Close()

//     reader := bufio.NewReader(os.Stdin)
//     data, err := reader.ReadString('\n')
//     if err != nil {
//         fmt.Println(err)
//         return
//     }
//     fmt.Println(data)
// }

func main() {
    scanner := bufio.NewScanner(os.Stdin)
    for scanner.Scan() {
        fmt.Println(scanner.Text()) // Println will add back the final '\n'
    }
    if err := scanner.Err(); err != nil {
        fmt.Fprintln(os.Stderr, "reading standard input:", err)
    }
}