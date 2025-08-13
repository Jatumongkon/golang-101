package main

import (
	"encoding/json"
	"fmt"
)

type employee struct {
	ID           int
	EmployeeName string
	Tel          string
}

func main() {
	data, _ := json.Marshal(employee{101, "Jatu", "090-xxx"}) // json.Marshal จะอ่านเฉพาะตัวพิมพ์ใหญ่
	fmt.Println(string(data))
}
