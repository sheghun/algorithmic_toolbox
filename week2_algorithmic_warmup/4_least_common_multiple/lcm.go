package main

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		panic(scanner.Err())
	}

	input := scanner.Text()
	numbers := strings.Fields(input)

	a, _ := strconv.Atoi(numbers[0])
	b, _ := strconv.Atoi(numbers[1])

	fmt.Println(lcm(a, b))
}

func gcd(a, b int) int {
	if b == 0 {
		return a
	}

	c := a % b

	return gcd(b, c)
}

func lcm(a, b int) string {
	if a == b {
		return strconv.Itoa(a)
	}

	base := big.NewInt(int64(gcd(a, b)))

	multiple := big.NewInt(0).Mul(big.NewInt(int64(a)), big.NewInt(int64(b)))

	return multiple.Div(multiple, base).String()
}
