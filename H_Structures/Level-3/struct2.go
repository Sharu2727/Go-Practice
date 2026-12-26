//Find the Employee with Highest Salary

package main

import "fmt"

type Employee struct {
	ID     int
	Name   string
	Salary float64
}

func main() {

	employees := []Employee{
		{101, "Amit", 30000},
		{102, "Rahul", 45000},
		{103, "Priya", 55000},
		{104, "Sneha", 40000},
	}

	highest := employees[0]

	for i := 1; i < len(employees); i++ {

		if employees[i].Salary > highest.Salary {
			highest = employees[i]
		}
	}

	fmt.Println("Highest Salary Employee")
	fmt.Println("ID:", highest.ID)
	fmt.Println("Name:", highest.Name)
	fmt.Println("Salary:", highest.Salary)
}
