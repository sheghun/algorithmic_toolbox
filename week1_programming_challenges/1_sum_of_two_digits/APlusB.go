package main

import "fmt"

// sumOfTwoDigits returns the sum of two integers
func sumOfTwoDigits(first, second int) int {
	return first + second
}

func main() {
	var a, b int
	fmt.Scan(&a, &b)
	fmt.Println(sumOfTwoDigits(a, b))
}
