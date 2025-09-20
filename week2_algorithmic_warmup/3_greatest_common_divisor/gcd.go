package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		panic("reading from input failed")
	}

	numbers := strings.Fields(scanner.Text())
	a, _ := strconv.Atoi(numbers[0])
	b, _ := strconv.Atoi(numbers[1])

	fmt.Println(gcd(a, b))
}

func gcd(a, b int) int {
	if b == 0 {
		return a
	}

	reminder := a % b

	return gcd(b, reminder)
}
