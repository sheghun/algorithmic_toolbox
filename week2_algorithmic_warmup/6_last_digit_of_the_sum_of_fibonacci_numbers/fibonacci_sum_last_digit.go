package main

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	if !scanner.Scan() {
		fmt.Println(0)
		return
	}

	text := scanner.Text()
	n, ok := big.NewInt(0).SetString(text, 10)
	if !ok {
		fmt.Println(0)
		return
	}

	fmt.Println(fibonacci_sum_last_digit(n))
}

func fibonacci_last_digits(n int64) []int {
	previous := int64(0)
	current := int64(1)
	sum := int64(1)

	arr := []int{0, 1}

	for i := int64(0); i < n-1; i++ {
		tmpPrevious := previous
		previous = current
		current = tmpPrevious + current
		sum += current
		arr = append(arr, int(sum%10))
	}

	return arr
}

func fibonacci_sum_last_digit(n *big.Int) int {
	// TODO: Implement efficient solution using Pisano period
	// For now, use naive approach for small n

	arr := fibonacci_last_digits(60)

	value := n.Mod(n, big.NewInt(60)).Int64()

	return arr[value]
}
