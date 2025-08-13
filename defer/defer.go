package main

import "fmt"

func add(value1, value2 float64) {
	result := value1 + value2
	fmt.Println("result : ", result)
}
func loop() {
	for i := 0; i < 10; i++ {
		fmt.Println("i = ", i)
	}
}
func deferloop() {
	for i := 0; i < 10; i++ {
		defer fmt.Println("j = ", i)
	}
}
func main() {
	// fmt.Println("Welcame to calculator")
	// defer fmt.Println("End") // defer ทำงานท้ายสุด last in first out
	// defer add(20, 10)
	// defer add(15, 15)
	// defer add(12, 12)

	loop()
	deferloop()
}
