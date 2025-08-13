package main

import "fmt"

var productName [4]string
var price [4]float32

func main() {
	productName[0] = "Macbook"
	productName[1] = "test"
	productName[2] = "test2"

	price := [4]float32{4000, 2000, 3000}
	fmt.Println(productName)
	fmt.Println(price)
}
