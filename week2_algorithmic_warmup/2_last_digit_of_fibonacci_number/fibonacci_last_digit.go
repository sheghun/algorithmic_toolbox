package main

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
	"strconv"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	if !scanner.Scan() {
		fmt.Println(0)
		return
	}

	text := scanner.Text()
	number, err := strconv.Atoi(text)
	if err != nil {
		fmt.Println(0)
		return
	}

	fmt.Println(fib_last_digit(number))
}

func fib_naive(n int) int {
	if n <= 1 {
		return n
	}

	return fib_naive(n-1) + fib_naive(n-2)
}

func fib(n int) string {
	if n == 0 {
		return "0"
	}

	if n <= 2 {
		return "1"
	}

	prev := big.NewInt(0)
	curr := big.NewInt(1)

	for i := 2; i <= n; i++ {
		tmp := big.NewInt(0).Add(prev, curr)
		prev = curr
		curr = tmp
	}

	return curr.String()
}

func fib_last_digit(n int) string {
	last_digits := []int{
		0,
		1,
		1,
		2,
		3,
		5,
		8,
		3,
		1,
		4,
		5,
		9,
		4,
		3,
		7,
		0,
		7,
		7,
		4,
		1,
		5,
		6,
		1,
		7,
		8,
		5,
		3,
		8,
		1,
		9,
		0,
		9,
		9,
		8,
		7,
		5,
		2,
		7,
		9,
		6,
		5,
		1,
		6,
		7,
		3,
		0,
		3,
		3,
		6,
		9,
		5,
		4,
		9,
		3,
		2,
		5,
		7,
		2,
		9,
		1,
		0,
	}

	circle := n % 60

	return strconv.Itoa(last_digits[circle])
}
