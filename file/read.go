package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("test.csv")
	if err != nil {
		panic(err)
	}
	count := 1
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		item := strings.Split(line, "\t")
		fmt.Println(item[1])
		// fmt.Printf("Line %d : %s \n", count, line)
		// fmt.Println(line)
		count++
	}
}
