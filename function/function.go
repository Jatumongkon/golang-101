package main

import "fmt"

func hello() {
	fmt.Println("hello")
}
func plus(value1 int, value2 int) int {
	// result := value1 + value2
	// fmt.Println(result)
	return value1 + value2
}

func plus3Value(value1, value2, value3 int) int {
	return value1 + value2 + value3
}
func main() {
	hello()
	fmt.Println(plus(1, 52))
	fmt.Println(plus3Value(1, 2, 3))
}
