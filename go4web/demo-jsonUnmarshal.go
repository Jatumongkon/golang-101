package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type employee struct {
	ID           int
	EmployeeName string
	Tel          string
}

func main() {
	e := employee{}
	err := json.Unmarshal([]byte(`{"ID":101 , "EmployeeName" :"Jatu" ,"Tel":"090-xxx"}`), &e)
	if err != nil {
		log.Fatal(err)

	}
	fmt.Println(e.EmployeeName)
}
