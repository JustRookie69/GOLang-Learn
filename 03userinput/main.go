package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	welcome := "welcome user"
	fmt.Println(welcome)

	//so we are gonna learn how can we take user input here
	reader := bufio.NewReader(os.Stdin)

	//after making reader create NewReader from bufio taking input from os standerd input

	//we do comma ok or error ok
	input, _ := reader.ReadString('\n') //we read as long as we do not get \n or entre
	fmt.Println("Thanks for typing: ", input)
}
