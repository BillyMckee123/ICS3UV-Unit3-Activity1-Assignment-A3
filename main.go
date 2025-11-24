package main
// Assignment A3 - Multiplication Table of 9
// No loops; prints table from 0 to 12

import "fmt"

func main() {
	number := 9

	fmt.Printf("0 X %d = %d\n", number, 0*number)
	fmt.Printf("1 X %d = %d\n", number, 1*number)
	fmt.Printf("2 X %d = %d\n", number, 2*number)
	fmt.Printf("3 X %d = %d\n", number, 3*number)
	fmt.Printf("4 X %d = %d\n", number, 4*number)
	fmt.Printf("5 X %d = %d\n", number, 5*number)
	fmt.Printf("6 X %d = %d\n", number, 6*number)
	fmt.Printf("7 X %d = %d\n", number, 7*number)
	fmt.Printf("8 X %d = %d\n", number, 8*number)
	fmt.Printf("9 X %d = %d\n", number, 9*number)
	fmt.Printf("10 X %d = %d\n", number, 10*number)
	fmt.Printf("11 X %d = %d\n", number, 11*number)
	fmt.Printf("12 X %d = %d\n", number, 12*number)
}
