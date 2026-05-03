package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/note/note"
	"example.com/note/todo"
)

type Saver interface {
	Save() error
	// Save(int, string) error  //method with parameters
}

// type Displayer interface {
// 	Display()
// }

type Outputtable interface {
	Saver
	Display()
	// Displayer
}

func main() {
	title, content := getNoteData()
	todoText := getUserInput("Todo text:")

	userNote, err := note.New(title, content)
	if err != nil {
		fmt.Println("Failed to create note")
		return
	}

	userTodo, err := todo.New(todoText)
	if err != nil {
		fmt.Println("Failed to create todo")
		return
	}

	err = outputData(userTodo)
	if err != nil {
		fmt.Println("Failed to save todo")
		return
	}
	outputData(userNote)

	// err = outputData(userNote)
	// if err != nil {
	// 	fmt.Println("Failed to save note")
	// 	return
	// }
}

func outputData(data Outputtable) error {
	data.Display()
	return saveData(data)
}

func saveData(data Saver) error {
	err := data.Save()
	if err != nil {
		fmt.Println("Failed to save note:")
		return err
	}
	fmt.Println("Note saved successfully!")
	return nil
}

func getNoteData() (string, string) {
	title := getUserInput("Note title:")

	content := getUserInput("Note content:")

	return title, content
}

func getUserInput(prompt string) string {
	fmt.Printf("%v ", prompt)

	reader := bufio.NewReader(os.Stdin)

	text, err := reader.ReadString('\n')

	if err != nil {
		fmt.Println("Error reading input:", err)
		return ""
	}

	text = strings.TrimSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\r")

	return text
}

// func printSomething(data any) {
func printSomething(data interface{}) {
	fmt.Println(data)
}