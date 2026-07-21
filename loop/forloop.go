package main

import "fmt"

const count = 15

func main() {
	// i := 0
	// for i < 10 {
	// 	fmt.Println("Value of i = ", i)
	// 	i = i + 1
	// }

	// for j := 0; j < count; j++ {
	// 	fmt.Println("j=", j)
	// }

	var input string
	//while loop
	for {
		fmt.Scanf("%s", &input)
		fmt.Println("Hello ", input)
		if input == "exit" {
			fmt.Println("done")
			break
		}
	}
}
