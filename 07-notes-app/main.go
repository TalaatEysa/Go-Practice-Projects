package main

import (
	"errors"
	"fmt"
)

func main() {
	title, content, err := getNoteData()
	if err != nil {
		fmt.Println("Failed to create note:", err)
		return
	}

}
func getNoteData() (string, string, error) {
	title, err := getUserInput("Note title:")
	if err != nil {
		fmt.Println("Error:", err)
		return "", "", err
	}
	content, err := getUserInput("Note content:")
	if err != nil {
		fmt.Println("Error:", err)
		return "", "", err
	}
	return title, content, nil
}

func getUserInput(prompt string) (string, error) {
	fmt.Print(prompt)
	var value string
	fmt.Scanln(&value)
	if value == "" {
		return "", errors.New("Invalid input")
	}
	return value, nil
}
