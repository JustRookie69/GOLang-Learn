package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type UserProfile struct {
	Name        string `json:"name"`         // Exported field
	Age         int    `json:"age"`          // Exported field
	PhoneNumber int    `json:"phone_number"` // Exported field
}

type UserData struct {
	ProfileName string `json:"profile_name"`
	Name        string `json:"name"`
	Password    string `json:"password"`
}

func main() {

	fmt.Println("Welcome to CLI ver G0.0.01")
	fmt.Println("Awaiting Command")
	reader := bufio.NewReader(os.Stdin)

	input, _ := reader.ReadString('\n')

	fmt.Println("Proccessing Command :-:", input)
	userInput := strings.TrimSpace(input)

	defineProcess(userInput, reader)
}

func defineProcess(input string, reader *bufio.Reader) {
	if input == "Create New File" || input == "createNew" {
		createFileEmpty(reader)
	} else if input == "Create User File" || input == "createUser" {
		createUserFile(reader)
	} else if input == "Add User" || input == "au" {
		createUserProfile(reader)
	} else if input == "q" {
		return
	} else {
		fmt.Println("Command not matched \n do you want to :-: \n Create Empty File (createNew) \n Create User File (createUser) \n Add User (au) \n Read File (rf) \n Edit File (ef)")
		main()
	}
	// else if input == "Create File" || input == "create" {
	// 	CreateFile()
	// } else if input == "Read File" || input == "rf" {
	// 	ReadFile()
	// } else if input == "Edit File" || input == "ef" {
	// 	fileEdit()
	// }
}

func isUserFileExist(userProfileFile string) {
	_, err := os.Stat(userProfileFile)
	if os.IsNotExist(err) {
		fmt.Println("json file does not exist creating json file ")
		file, err := os.Create("./userProfile.json")
		if err != nil {
			fmt.Println("Json file can not be created", err)
		}
		defer file.Close()
	}
}

func addDataToJson(newUserProfileData UserData, filePath string) {
	var profiles []UserData //here we created a slice

	//now reading userProfile

	file, err := os.Open(filePath)
	if err == nil {
		defer file.Close()
		json.NewDecoder(file).Decode(&profiles) //here we decoded json file and stored all the data to profiles slice(pro arr hehehe)
	} else if os.IsNotExist(err) {
		isUserFileExist("./userProfile.json")
		fmt.Println("File does not exist. A new one will be created.")
	} else {
		fmt.Println(err)
		main()
	}

	//apending new data to old data
	profiles = append(profiles, newUserProfileData)

	//re write data so we open again

	file, err = os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		fmt.Println("err creating write 76", err)
	}
	defer file.Close()

	//again writing back to json file
	encode := json.NewEncoder(file) // we wanna encode this file
	encode.SetIndent("", "  ")      //formating json

	err = encode.Encode(profiles)
	if err != nil {
		// If there's an error during writing, print it
		fmt.Println("Error writing to file:", err)
	} else {
		fmt.Println("Data entered")
		main()
	}
}

func checkUserProfileExist(userProfileName string, filepath string) bool {
	file_path := filepath
	file, err := os.Open(file_path)
	if err != nil {
		if os.IsNotExist(err) {
			isUserFileExist(filepath)
		} else {
			fmt.Println(err)
		}
	}
	defer file.Close()

	var profiles []UserData //defining slice

	//decoding json file
	err = json.NewDecoder(file).Decode(&profiles)
	if err != nil {
		fmt.Println("Issue while cross checking id's LN131 \n", err)
		return false
	}

	//looping and checking all the names with userProfileName

	for _, i := range profiles {
		if i.ProfileName == userProfileName {

			return true
		}
	}
	return false
}

func createUserProfile(reader *bufio.Reader) {
	userProfileFile := "./userProfile.json"
	isUserFileExist(userProfileFile)

	fmt.Println("Please entre User Name")
	userNameInput, _ := reader.ReadString('\n')
	userName := strings.TrimSpace(userNameInput)

	fmt.Println("Please Entre Profile Name")
	userProfileName, _ := reader.ReadString('\n')
	userProfile := strings.TrimSpace(userProfileName)

	if checkUserProfileExist(userProfile, userProfileFile) {
		fmt.Printf("Profile Name %v already exist try Again ", userProfile)
		return

	}

	fmt.Println("Please Entre password")
	userPasswordInput, _ := reader.ReadString('\n')
	userPassword := strings.TrimSpace(userPasswordInput)

	fmt.Println("do you like to see your Password yes (y) or no (n)")
	authCheckInp, _ := reader.ReadString('\n')
	authCheck := strings.TrimSpace(authCheckInp)
	if authCheck == "y" {
		fmt.Printf("your Desired Profle Name for %v is %v, your password is %v \n", userName, userProfile, userPassword)
	} else {
		fmt.Println(authCheck)
		fmt.Println("Denied, returning to main()")
		main()
		return
	}

	userProfileData := UserData{userProfile, userName, userPassword}
	addDataToJson(userProfileData, userProfileFile)
}

func createFileEmpty(reader *bufio.Reader) {

	fmt.Println("What would be name of the file")
	userFile, _ := reader.ReadString('\n')
	//userFile = userFile[:len(userFile)-1] // removes \n like trim space
	userFile = strings.TrimSpace(userFile)
	fmt.Printf("Creating File %v in Default Location \n", userFile)
	fileDirectry := "./" + userFile
	NewFile, err := os.Create(fileDirectry)
	if err != nil {
		fmt.Println(err)
		return
	} else {
		fmt.Printf("File %v is successfully Created in %v", userFile, NewFile)
		main()
	}

	defer NewFile.Close()
}

func createUserFile(reader *bufio.Reader) {
	fmt.Println("What is the Name of User")
	createFileInput, _ := reader.ReadString('\n')

	userName := strings.TrimSpace(createFileInput)

	fmt.Printf("Creating New File for %v \n", userName)

	fmt.Println("User age")
	userAge, _ := reader.ReadString('\n')
	userAge = strings.TrimSpace(userAge)
	age, err := strconv.Atoi(userAge)
	if err != nil {
		fmt.Println(err)
		main()
	}
	fmt.Println("User contact number")
	userNumber, _ := reader.ReadString('\n')
	userNumber = strings.TrimSpace(userNumber)
	num, err := strconv.Atoi(userNumber)
	if err != nil {
		handleRetry(reader)
	}

	id := UserProfile{userName, age, num}
	fmt.Println(id)

	//converting to JSON
	userData, err := json.MarshalIndent(id, "", "  ")
	if err != nil {
		fmt.Println("Error serializing user profile:", err)
		return
	}

	fileAdd := "./" + id.Name + ".json"
	userFile, err := os.Create(fileAdd)
	if err != nil {
		fmt.Println("err creating file \n", err)
		handleRetry(reader)
	}
	defer userFile.Close()

	//writing file
	_, err = userFile.Write(userData)
	if err != nil {
		fmt.Println("there was an error during write \n", err)
		handleRetry(reader)
		return
	} else {
		fmt.Println("Write Successfull")
	}
}

func handleRetry(reader *bufio.Reader) {
	fmt.Println("To Main? Y, N or R")
	taskAwait, _ := reader.ReadString('\n')
	taskAwait = strings.TrimSpace(taskAwait)

	if taskAwait == "Y" {
		main()
	} else if taskAwait == "N" {
		return
	} else if taskAwait == "R" {
		createUserFile(reader)
	} else {
		return
	}
}
