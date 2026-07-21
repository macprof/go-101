package main

import "fmt"

type employee struct {
	empId   string
	empName string
	phone   string
}

func main() {
	// employee1 := employee{
	// 	empId:   "E001",
	// 	empName: "John Doe",
	// 	phone:   "123-456-7890",
	// }
	// fmt.Println("Employee ID:", employee1.empId)
	empList := []employee{}
	emp1 := employee{
		empId:   "E001",
		empName: "John Doe",
		phone:   "123-456-7890"}

	empList = append(empList, emp1)

	// empList[0] = employee{
	// 	empId:   "E001",
	// 	empName: "John Doe",
	// 	phone:   "123-456-7890",
	// }
	// empList[1] = employee{
	// 	empId:   "E002",
	// 	empName: "Jane Smith",
	// 	phone:   "987-654-3210",
	// }
	// empList[2] = employee{
	// 	empId:   "E003",
	// 	empName: "Alice Johnson",
	// 	phone:   "555-555-5555",
	// }
	fmt.Println("Employee List:", empList)

}
