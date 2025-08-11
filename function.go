//no parameter no return function

// package main

// import "fmt"

// func sayHello() {
// 	fmt.Println("Hello, Imu bhai!")
// }

// func RunSayHello() {
// 	sayHello()
// }

//function with parameters and no return value

// package main

// import "fmt"

// func add(num1 int, num2 int) {
// 	sum := num1 + num2
// 	fmt.Println("sum is:", sum)

// }

// func main() {

// 	a := 10
// 	b := 28

// 	add(a, b)
// }

// function with parameters and return value
// package main

// import "fmt"

// func add(a int, b int) int {
// 	return a + b
// }

// func main() {
// 	result := add(10, 5)
// 	fmt.Println("Result:", result)
// }

// fucntion with multiple return values
package main

import "fmt"

func calculate(a int, b int) (int, int) {
	sum := a + b
	diff := a - b
	return sum, diff
}

func main() {
	a := 10
	b := 5

	p, q := calculate(a, b)

	fmt.Println("sum", p, "diff", q)
}
