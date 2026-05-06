package main

import "fmt"

type transformFn func(int) int

func main() {
	numbers := []int{1, 2, 3, 4}
	doubled := transformNumbers(&numbers, double)
	tripled := transformNumbers(&numbers, triple)

	fmt.Println("Original numbers:", numbers)
	fmt.Println("Doubled numbers: ", doubled)
	fmt.Println("Tripled numbers: ", tripled)

}

func transformNumbers(numbers *[]int, transformer transformFn) []int {
	dNumbers := []int{}
	for _, val := range *numbers {
		dNumbers = append(dNumbers, transformer(val))
	}
	return dNumbers
}

func double(number int) int {
	return number * 2
}
func triple(number int) int {
	return number * 3
}

