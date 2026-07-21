package main

import "fmt"

func add(value1, value2 float64) {
	result := value1 + value2
	fmt.Println("result:", result)
}
func loop() {
	for i := 0; i < 10; i++ {
		fmt.Println(i)
	}
}
func deferLoop() {
	for i := 0; i < 10; i++ {
		defer fmt.Println("defer:", i)
	}
}
func main() {
	// fmt.Println("well")
	// defer fmt.Println("end")
	// defer add(10, 20)
	// defer add(15, 15)
	// defer add(12, 12)
	loop()
	deferLoop()
}
