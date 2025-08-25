package main

import "fmt"

func add(num1 int, num2 int) int { //num1 =10 and num2=20 are parameters
	sum := num1 + num2

	return sum
}

func twonumbers(num1 int, num2 int) (int, int) {

	sum := num1 + num2
	diff := num1 - num2

	return sum, diff
}

func main() {

	a := 10
	b := 20
	result := add(a, b) //a=10 and b=20 are arguments
	fmt.Println("Result is:", result)

	p, q := twonumbers(a, b) //a=10 and b=20 are arguments
	fmt.Println("sum is:", p, "diff is:", q)
}
