package main

import (
	"bufio"
	"fmt"
	"math/big"
	"math/rand"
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

	fmt.Println(fib(number))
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

	arr := make([]*big.Int, n+1)

	arr[0] = big.NewInt(0)
	arr[1] = big.NewInt(1)

	for i := 2; i <= n; i++ {
		arr[i] = big.NewInt(0).Add(arr[i-1], arr[i-2])
	}

	return arr[n].String()
}

func test_fib() {
	limit := rand.Intn(10000000) + 1

	for i := 0; i < limit; i++ {
		value := rand.Intn(1000) + 1

		fmt.Println(value)
		// naive := fib_naive(value)
		fast := fib(value)

		// fmt.Printf("naive: %d == fast: %d\n", naive, fast)
		fmt.Println("fast: ", fast)

	}
}
