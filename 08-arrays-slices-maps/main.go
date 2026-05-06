package main

import "fmt"

func main() {
	// make with slices
	userNames := make([]string, 2, 5)

	userNames[0] = "John"
	userNames[1] = "Jane"
	fmt.Println(userNames)

	userNames = append(userNames, "Talaat")
	userNames = append(userNames, "Eysa")
	fmt.Println(userNames)

	// make with maps
	courseRatings:= make(map[string]float64, 3)

	courseRatings["Go"] = 4.7
	courseRatings["Python"] = 4.8
	courseRatings["angular"] = 4.7
	fmt.Println(courseRatings)

}
