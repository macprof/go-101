package main

import "fmt"

func zeroValue(value int) {
	value = 0
}

// * is pointer
func zeroPointer(pointer *int) {
	*pointer = 0
}

func main() {
	i := 1
	fmt.Println("Value of i = ", i)
	zeroValue(i)
	fmt.Println("Value of i after calling zeroValue function = ", i)
	zeroPointer(&i)
	fmt.Println("Value of i after calling zeroPointer function = ", &i)

}
