package main

import "fmt"

var productName [4]string
var price [4]float64

func main() {
	productName[0] = "Laptop"
	productName[1] = "Smartphone"
	productName[2] = "Tablet"
	productName[3] = "Smartwatch"

	price := [4]float64{999.99, 699.99, 399.99, 199.99}

	fmt.Println(productName)
	fmt.Println(price)
}
