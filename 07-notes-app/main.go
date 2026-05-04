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
	printSomething(10)
	printSomething(3.14)
	printSomething("Hello")
	result := add(5.0, 10.5)
	fmt.Println("Result:", result)

	title, content := getNoteData()
	todoText := getUserInput("Todo text:")

	userTodo, err := todo.New(todoText)
	if err != nil {
		fmt.Println("Failed to create todo")
		return
	}

	printSomething(userTodo)

	userNote, err := note.New(title, content)
	if err != nil {
		fmt.Println("Failed to create note")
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
func printSomething(value interface{}) {
	typedVal, ok := value.(int)
	if ok {
		fmt.Println("Integer", typedVal)
		return
	}
	floatVal, ok := value.(float64)
	if ok {
		fmt.Println("Float", floatVal)
		return
	}
	strVal, ok := value.(string)
	if ok {
		fmt.Println("String", strVal)
		return
	}

	// switch value.(type) {
	// case int:
	// 	fmt.Println("Integer", value)
	// case float64:
	// 	fmt.Println("Float", value)
	// case string:
	// 	fmt.Println("String", value)
	// 	// default:
	// fmt.Println("Unknown type")
	// }
}

func add[T int | float64 | string](a, b T) T {
	return a + b
}
