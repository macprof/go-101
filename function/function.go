package main

import "fmt"

func hello() {
	fmt.Println("Hello, World!")
}

func plus(a int, b int) int {
	return a + b
}

func plus3value(a, b, c int) int {
	return a + b + c
}

func main() {
	hello()
	plusResult := plus(10, 20)
	plus3valueResult := plus3value(10, 20, 30)
	fmt.Println("plusResult = ", plusResult)
	fmt.Println("plus3valueResult = ", plus3valueResult)

}
