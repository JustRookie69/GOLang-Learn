package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func elo() {
	fmt.Println("this is file is considered revision topic that will be covered are \n variables \n inputs \n conversion \n taking time")

	fmt.Println("Give input name")
	var reader *bufio.Reader = bufio.NewReader(os.Stdin)

	// 	In Go, *bufio.Reader represents a pointer to a bufio.Reader type. Let me break this down:
	// bufio.Reader is a type that provides buffered reading functionality
	// The * means it's a pointer to that type
	// Think of it as a "reference" to a buffered reader object
	// The bufio.Reader is commonly used for efficient reading operations because:
	// It wraps an underlying I/O object (like os.Stdin in your case)
	// It provides buffering, meaning it reads larger chunks of data at once and stores them in memory
	// This reduces the number of actual read operations from the source, improving performance

	var userInput string
	var errUserName error
	var userValue string
	var presentTime time.Time = time.Now()

	userInput, errUserName = reader.ReadString('\n')
	if errUserName != nil {
		fmt.Println(errUserName)
	} else {
		fmt.Println("Your username is:", userInput)
	}

	fmt.Println("Entre number so i will add 1 to it", userInput)
	userValue, _ = reader.ReadString('\n')

	userValueint, err := strconv.Atoi(strings.TrimSpace(userValue))
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(userValueint, " is the value and by adding 1 to it, becomes:", userValueint+1)
	}

	fmt.Println("This was done on")

	fmt.Println(presentTime)
	fmt.Println("o.o reFormated version")
	fmt.Println(presentTime.Format("01-02-2006 3:04 Monday"))

	fmt.Println("out of general knowledge 26 of august of 1947 was")
	customDate := time.Date(1947, time.August, 26, 12, 00, 00, 00, time.Local)
	fmt.Println(customDate.Format("2-1-2006 3:04"))

}
