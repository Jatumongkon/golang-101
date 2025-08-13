package main

import "fmt"

var product = make(map[string]float64)

func main() {
	fmt.Println("product =", product)
	// add ข้อมูล

	product["Macbook"] = 40000
	fmt.Println("product =", product)
	product["test"] = 50000
	fmt.Println("product =", product)
}
