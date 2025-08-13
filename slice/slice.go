package main

import "fmt"

func main() {
	var courseName []string
	courseName = []string{"Java", "python"}
	fmt.Println(courseName)
	courseName = append(courseName, "C#", "GO", "HTML", "CSS")
	fmt.Println(courseName)
	couresWeb := courseName[4:6]
	fmt.Println(couresWeb)

}
