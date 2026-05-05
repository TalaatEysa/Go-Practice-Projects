package main

import "fmt"

func main() {
	userNames := make([]string, 2, 5)

	userNames[0] = "John"
	userNames[1] = "Jane"
	fmt.Println(userNames)

	userNames = append(userNames, "Talaat")
	userNames = append(userNames, "Eysa")
	fmt.Println(userNames)
}
