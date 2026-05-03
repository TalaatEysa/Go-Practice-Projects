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

	userTodo.Display()
	err = saveData(userTodo)
	if err != nil {
		fmt.Println("Failed to save todo")
		return
	}

	userNote.Display()
	err = saveData(userNote)
	if err != nil {
		fmt.Println("Failed to save note")
		return
	}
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
