package main

import "fmt"

func main() {
	fmt.Println("hey there")

	var number int = 21
	var ptr = &number

	fmt.Println("number _______ is", ptr)
	fmt.Println("number _____ is ", *ptr)
	*ptr = *ptr * 2
	fmt.Println("x2 in it is:", number)
}
