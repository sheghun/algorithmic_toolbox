package main

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		panic(scanner.Err().Error())
	}

	texts := strings.Fields(scanner.Text())
	n, _ := big.NewInt(0).SetString(texts[0], 10)
	m, _ := big.NewInt(0).SetString(texts[1], 10)

	fmt.Println(fib_huge_pisano(n, m))
}

func fib_huge(n, m *big.Int) string {
	prev := big.NewInt(0)
	curr := big.NewInt(1)

	if n.Cmp(prev) == 0 {
		return "0"
	}

	if n.Cmp(curr) == 0 {
		return curr.Mod(curr, m).String()
	}

	addition := big.NewInt(1)

	for i := big.NewInt(2); i.Cmp(n) <= 0; i = i.Add(i, addition) {
		tmp := big.NewInt(0).Add(prev, curr)
		prev = curr
		curr = tmp
	}

	fmt.Println(curr)

	mod := curr.Mod(curr, m)

	return mod.String()
}

func fib_huge_pisano(n, m *big.Int) string {
	// Find Pisano period
	period := findPisanoPeriod(m)

	// Reduce n modulo the period
	nReduced := new(big.Int).Mod(n, period)

	// Compute F(nReduced) mod m
	return fibMod(nReduced, m)
}

func findPisanoPeriod(m *big.Int) *big.Int {
	prev := big.NewInt(0)
	curr := big.NewInt(1)

	for i := big.NewInt(0); ; i.Add(i, big.NewInt(1)) {
		tmp := new(big.Int).Add(prev, curr)
		tmp.Mod(tmp, m)
		prev = curr
		curr = tmp

		// Check if we've returned to (0, 1)
		if prev.Cmp(big.NewInt(0)) == 0 && curr.Cmp(big.NewInt(1)) == 0 {
			return new(big.Int).Add(i, big.NewInt(1))
		}
	}
}

func fibMod(n, m *big.Int) string {
	if n.Cmp(big.NewInt(0)) == 0 {
		return "0"
	}
	if n.Cmp(big.NewInt(1)) <= 0 {
		return "1"
	}

	prev := big.NewInt(0)
	curr := big.NewInt(1)

	for i := big.NewInt(2); i.Cmp(n) <= 0; i.Add(i, big.NewInt(1)) {
		tmp := new(big.Int).Add(prev, curr)
		tmp.Mod(tmp, m)
		prev = curr
		curr = tmp
	}

	return curr.String()
}
