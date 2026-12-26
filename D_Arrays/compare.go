package main

import "fmt"

func main() {
	arr1 := [4]int{10, 20, 30, 40}
	arr2 := [4]int{10, 20, 30, 40}

	if arr1 == arr2 {
		fmt.Println("Arrays are equal")
	} else {
		fmt.Println("Arrays are not equal")
	}
}
