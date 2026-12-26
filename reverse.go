package main

import "fmt"

func main() {
	a1 := 123
	var n int
	reverse := 0

	fmt.Print("Enter a number: ")
	fmt.Scan(&n)

	for n > 0 {
		digit := n % 10
		reverse = reverse*10 + digit
		n = n / 10
	}

	fmt.Println("Reversed number:", reverse)
}
