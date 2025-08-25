package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	fmt.Println("We are gonna ask for your input")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')

	fmt.Println("so you know how to take input hoping you gave int add 1 on", input)

	num, err := strconv.ParseFloat(strings.TrimSpace(input), 32)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("you added number is:", num+1)
	}

	fmt.Println("Cool you did this on")
	// fmt.Println("as string")
	// var presentTime string = time.Now().Format(time.RFC3339)

	// fmt.Println("as int")
	// var presentTime int = int(time.Now().Unix())

	presentTime := time.Now()
	fmt.Println(presentTime)
	fmt.Println(presentTime.Format("01-02-2006 Monday 15:42"))

	//creating custom date
	fmt.Println("custom date")
	customDate := time.Date(2025, time.January, 11, 01, 24, 24, 24, time.Local)
	fmt.Println(customDate.Format("01-02-2006 15:04 Monday"))

}
