//Find the second highest marks)

package main

import "fmt"

type Student struct {
	Name  string
	Marks int
}

func main() {

	students := []Student{
		{"Amit", 85},
		{"Rahul", 95},
		{"Priya", 75},
		{"Sneha", 90},
		{"Karan", 80},
	}

	highest := students[0].Marks
	secondHighest := -1

	for i := 1; i < len(students); i++ {

		marks := students[i].Marks

		if marks > highest {
			secondHighest = highest
			highest = marks

		} else if marks < highest && marks > secondHighest {
			secondHighest = marks
		}
	}

	fmt.Println("Highest Marks:", highest)
	fmt.Println("Second Highest Marks:", secondHighest)

}
