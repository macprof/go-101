package main

import "fmt"

var numberInt, numberInt2 int = 10, 20

var msg = "Hello, World!"

func main() {
	numberFloat := 3.14

	fmt.Println(numberInt)
	fmt.Println(numberFloat)
	fmt.Println(msg)
	fmt.Println(numberInt2 + numberInt)
	fmt.Println(float64(numberInt2) + numberFloat)
	// Your code here
}
