package main

import (
	"fmt"

	"example.com/structs/user"
)

func main() {
	userFirstName := getUserData("Please enter your first name: ")
	userLastName := getUserData("Please enter your last name: ")
	userBirthDate := getUserData("Please enter your birthdate (MM/DD/YYYY): ")

	var appUser *user.User
	appUser, err := user.New(userFirstName, userLastName, userBirthDate)

	// appUser, err := user.NewUser(userFirstName, userLastName, userBirthDate)
	if err != nil {
		fmt.Println("Error creating user:", err)
		return
	}

	adminUser := user.NewAdmin("admin@example.com", "password123")
	adminUser.OutputUserData()
	adminUser.ClearUserName()
	adminUser.OutputUserData()
	// ... do something awesome with that gathered data!

	appUser.OutputUserData()
	appUser.ClearUserName()
	appUser.OutputUserData()

}

func getUserData(promptText string) string {
	fmt.Print(promptText)
	var value string
	fmt.Scanln(&value)
	return value
}
