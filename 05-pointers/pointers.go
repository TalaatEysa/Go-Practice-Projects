package main

import "fmt"

func main() {
	// regular variable
	age := 32
	// fmt.Println("Age:", age)
	// fmt.Println("Adult years:", getAdultYears(age))

	// pointer variable
	// var agePointer *int
	// agePointer = &age
	agePointer := &age
	fmt.Println("Age pointer:", agePointer)
	fmt.Println("Age pointer value:", *agePointer)
	fmt.Println("Adult years:", getAdultYears(agePointer))
	fmt.Println("Age after calling getAdultYears:", age)
}

// func getAdultYears(age int) int {
// 	return age - 18
// }

func getAdultYears(age *int) int {
	// return *age - 18
	// mutate the value of age
	*age = *age - 18
	return *age
}