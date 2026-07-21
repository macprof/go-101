package main

import "fmt"

var product = make(map[string]float64)

func main() {

	//add
	product["Laptop"] = 999.99
	product["Smartphone"] = 699.99
	product["Tablet"] = 399.99
	product["Smartwatch"] = 199.99

	//delete
	delete(product, "Smartwatch")

	//update
	product["Laptop"] = 700
	fmt.Println("product = ", product)

	value1 := product["Laptop"]
	fmt.Println("value1 = ", value1)

	courseName := map[string]string{
		"101": "Go Programming"}
	fmt.Println(courseName)
}
