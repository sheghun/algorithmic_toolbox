package main

import (
	"bufio"
	"fmt"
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
	n, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		fmt.Println(0)
		return
	}

	fmt.Println(fibonacci_sum_last_digit(n))
}

func fibonacci_sum_naive(n int64) int {
	if n <= 1 {
		return int(n)
	}

	previous := int64(0)
	current := int64(1)
	sum := int64(1)

	for i := int64(0); i < n-1; i++ {
		tmpPrevious := previous
		previous = current
		current = tmpPrevious + current
		sum += current
	}

	return int(sum % 10)
}

func fibonacci_sum_last_digit(n int64) int {
	// TODO: Implement efficient solution using Pisano period
	// For now, use naive approach for small n
	if n < 100 {
		return fibonacci_sum_naive(n)
	}




	return 0 // Placeholder
}
