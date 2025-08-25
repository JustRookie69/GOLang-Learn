package main

import "fmt"

func main() {
	fmt.Println("hey there again")
	var myarr [4]int
	myarr[0] = 1
	myarr[1] = 2
	myarr[3] = 4
	myarr[2] = 3
	fmt.Println(myarr)

	var arr2 = [4]int{1, 2, 3, 4}
	fmt.Println("arrr2", arr2)

}
