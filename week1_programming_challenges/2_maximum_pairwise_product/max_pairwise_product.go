package main

import (
	"bufio"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

func main() {
	// Uncomment these lines to test with known failing cases
	// testCase5()
	// return

	scanner := bufio.NewScanner(os.Stdin)

	// Read first line (number of elements) and ignore it
	if !scanner.Scan() {
		fmt.Println(0)
		return
	}
	// n, err := strconv.Atoi(scanner.Text())
	// if err != nil {
	// 	panic(err)
	// }

	// Read second line (the array)
	if !scanner.Scan() {
		fmt.Println(0)
		return
	}
	line := scanner.Text()

	// Check for scanner errors
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	arr := strings.Fields(line)
	numbers := make([]int, len(arr))

	for i := 0; i < len(arr); i++ {
		s := arr[i]
		num, _ := strconv.Atoi(s)
		numbers[i] = num
	}

	res := max2(numbers)
	fmt.Println(res.String())
}

func testCase5() {
	// Common failing test cases for maximum pairwise product
	testCases := [][]int{
		{1, 2, 3},                // Simple case
		{100000, 90000},          // Large numbers
		{1, 1},                   // Duplicates
		{0, 0},                   // Zeros
		{-1, -2, -3},             // Negative numbers
		{100000, 100000, 100000}, // All same large numbers
		{1, 2, 3, 4, 5},          // Increasing sequence
		{5, 4, 3, 2, 1},          // Decreasing sequence
	}

	for i, testCase := range testCases {
		result1 := max(testCase)
		result2 := max2(testCase)
		fmt.Printf("Test %d: %v\n", i+1, testCase)
		fmt.Printf("  max():  %s\n", result1.String())
		fmt.Printf("  max2(): %s\n", result2.String())
		if result1.Cmp(result2) != 0 {
			fmt.Printf("  *** MISMATCH! ***\n")
		}
		fmt.Println()
	}
}

func max(arr []int) *big.Int {
	// write your code here
	if len(arr) < 2 {
		return big.NewInt(0)
	}

	maxProduct := big.NewInt(0)
	for i := 0; i < len(arr); i++ {
		for j := i + 1; j < len(arr); j++ {
			product := big.NewInt(int64(arr[i]))
			product.Mul(product, big.NewInt(int64(arr[j])))
			if product.Cmp(maxProduct) > 0 {
				maxProduct.Set(product)
			}
		}
	}

	return maxProduct
}

func max2(arr []int) *big.Int {
	if len(arr) < 2 {
		return big.NewInt(0)
	}

	// Find the two largest numbers
	max1, max2 := arr[0], arr[1]
	if max1 < max2 {
		max1, max2 = max2, max1
	}

	for i := 2; i < len(arr); i++ {
		value := arr[i]
		if value > max1 {
			max2 = max1
			max1 = value
		} else if value > max2 {
			max2 = value
		}
	}

	// Find the two smallest numbers
	min1, min2 := arr[0], arr[1]
	if min1 > min2 {
		min1, min2 = min2, min1
	}

	for i := 2; i < len(arr); i++ {
		value := arr[i]
		if value < min1 {
			min2 = min1
			min1 = value
		} else if value < min2 {
			min2 = value
		}
	}

	// Compare product of two largest vs product of two smallest
	productLargest := big.NewInt(int64(max1))
	productLargest.Mul(productLargest, big.NewInt(int64(max2)))

	productSmallest := big.NewInt(int64(min1))
	productSmallest.Mul(productSmallest, big.NewInt(int64(min2)))

	if productLargest.Cmp(productSmallest) > 0 {
		return productLargest
	}
	return productSmallest
}

func stressTest() {
	for {
		for i := 0; i < 10^5; i++ {
			// generate random length
			length := rand.Intn(1000) + 1
			// length := 10
			arr := make([]int, length)
			for j := 0; j < length; j++ {
				arr[j] = rand.Intn(1000000) + 1
			}
			// arr1 := []int{49888, 17054, 10790, 91491, 98213, 65715, 19311, 52382, 29789, 13815}
			arr1 := arr
			fmt.Println(arr1)
			ans1 := max(arr1)
			ans2 := max2(arr1)

			// fmt.Println(ans2)
			if ans1.Cmp(ans2) != 0 {
				fmt.Println("Wrong answer ", ans1, " ", ans2)
				os.Exit(1)
			}
		}
	}
}
