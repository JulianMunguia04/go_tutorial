package main

import "fmt"

func main() {
	printMe("sui")
	var result, remainder = intDivision(1, 2)
	fmt.Println(result, remainder)
}

func printMe(printValue string) {
	fmt.Println(printValue)
}

func intDivision(numerator int, denominator int) (int, int) {
	var result int = numerator / denominator
	var remainder int = numerator % denominator
	return result, remainder
}
