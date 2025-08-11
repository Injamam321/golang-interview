package main

import "fmt"

func main() {
	day := "Friday"

	switch day {
	case "Saturday", "Sunday":
		fmt.Println("Weekend")
	case "Monday":
		fmt.Println("Start of the week")
	default:
		fmt.Println("Midweek")
	}
}
