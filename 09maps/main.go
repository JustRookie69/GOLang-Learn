package main

import "fmt"

func main() {
	fmt.Println("we are gonna learn maps")

	myaps := make(map[string]string)
	myaps["JS"] = "javascript"
	myaps["RB"] = "Ruby"
	myaps["PY"] = "python"
	myaps["JSX"] = "xasdx"

	fmt.Println("the maps is:", myaps)
	for key, value := range myaps {
		fmt.Printf("The Value to key: %v is: %v \n", key, value)
	}
	delete(myaps, "JSX")
}
