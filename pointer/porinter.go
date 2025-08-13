package main

import "fmt"

func zerovalue(ivalue int) {
	ivalue = 0
}
func zeroPointer(ipointer *int) {
	*ipointer = 0
}

func main() {
	i := 1
	fmt.Println("i =", i)
	zerovalue(i)
	fmt.Println("i =>zerovalue = ", i)
	zeroPointer(&i)
	fmt.Println("i =>zeroPointer = ", i)
}
