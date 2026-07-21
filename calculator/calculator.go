package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var reader = bufio.NewReader(os.Stdin)

func main() {
	value1 := getInput(" value1 =")
	value2 := getInput(" value2 =")

	var result float64
	switch operator := getOperator(); operator {
	case "+":
		result = add(value1, value2)
	case "-":
		result = sub(value1, value2)
	case "*":
		result = mul(value1, value2)
	case "/":
		result = div(value1, value2)
	default:
		panic("operator is not valid")
	}

	fmt.Printf("Result is %v", result)
}

func add(value1, value2 float64) float64 {
	return value1 + value2
}

func sub(value1, value2 float64) float64 {
	return value1 - value2
}

func mul(value1, value2 float64) float64 {
	return value1 * value2
}

func div(value1, value2 float64) float64 {
	return value1 / value2
}

func getOperator() string {
	fmt.Print("operator is (+ - * /):")
	op, _ := reader.ReadString('\n')
	return strings.TrimSpace(op)
}

func getInput(prompt string) float64 {
	fmt.Printf("%v", prompt)
	input, _ := reader.ReadString('\n')
	value, err := strconv.ParseFloat(strings.TrimSpace(input), 64)
	if err != nil {
		message, _ := fmt.Scanf("%v must number", prompt)
		panic(message)
	}
	return value
}
