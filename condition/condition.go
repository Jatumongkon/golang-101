package main

import "fmt"

var point int

func main() {

	fmt.Scanf("%d", &point)
	fmt.Println(point)
	if point >= 80 {
		fmt.Println("A")

	} else if point >= 70 {
		fmt.Println("B")

	} else if point >= 60 {
		fmt.Println("c")

	} else {
		fmt.Println("D")
	}
}
