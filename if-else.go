package main

import "fmt"

func main() {
    number := 7

    if number%2 == 0 {
        fmt.Println("Even number")
    } else if number%3 == 0 {
        fmt.Println("Divisible by 3")
    } else {
        fmt.Println("Odd number")
    }
}
