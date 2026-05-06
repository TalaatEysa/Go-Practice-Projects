package main

import "fmt"

type floatMap map[string]float64

func (m floatMap) output() {
	fmt.Println(m)
}

func main() {
	// make with slices
	userNames := make([]string, 2, 5)

	userNames[0] = "John"
	// userNames[1] = "Jane"
	fmt.Println(userNames)

	userNames = append(userNames, "Talaat")
	userNames = append(userNames, "Eysa")
	fmt.Println(userNames)

	// make with maps
	fmt.Println("------Make with maps------")
	courseRatings := make(floatMap, 3)

	courseRatings["Go"] = 4.7
	courseRatings["Python"] = 4.8
	courseRatings["angular"] = 4.7
	courseRatings.output()
	// fmt.Println(courseRatings)

	// for loop
	fmt.Println("------For loop with slices------")
	for index, value := range userNames {
		fmt.Println(index, value)
	}
	
	fmt.Println("------For loop with maps------")
	for key, value := range courseRatings {
		fmt.Println(key, value)
	}
}
