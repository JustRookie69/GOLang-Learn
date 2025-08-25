package main

import "fmt"

type User struct {
	Name   string
	Gender string
	Age    int
	Honest bool
}

func main() {
	fmt.Println("Here we are gonnna study struct")

	Shivi := User{"Shivi", "Male", 21, true}
	fmt.Println(Shivi.Age)
}
