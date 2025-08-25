package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

const url = "https://music.youtube.com/"

func main() {
	// Perform the HTTP GET request
	response, err := http.Get(url)
	if err != nil {
		fmt.Println("Error fetching the URL:", err)
		return
	}
	defer response.Body.Close()

	// Check the status code
	if response.StatusCode != http.StatusOK {
		fmt.Printf("Error: received status code %d\n", response.StatusCode)
		return
	}

	// Read the response body
	dataBytes, err := ioutil.ReadAll(response.Body)
	if err != nil {
		fmt.Println("Error reading the response body:", err)
		return
	}

	// Convert bytes to a string and print
	content := string(dataBytes)
	fmt.Println("Content:", content)
}
