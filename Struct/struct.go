package main

import "fmt"

type employee struct {
	employeeID   string
	employeeName string
	phone        string
}

func main() {
	employee1 := employee{
		employeeID:   "101",
		employeeName: "test",
		phone:        "090-xxx",
	}

	fmt.Println(employee1)
	employeeList := [3]employee{}

	employeeList[0] = employee{
		employeeID:   "102",
		employeeName: "test",
		phone:        "090-xxx",
	}
	employeeList[1] = employee{
		employeeID:   "3",
		employeeName: "test",
		phone:        "090-xxx",
	}
	employeeList[02] = employee{
		employeeID:   "4",
		employeeName: "test",
		phone:        "090-xxx",
	}

	fmt.Println(employeeList)

}
