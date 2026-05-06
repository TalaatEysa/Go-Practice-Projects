package functionsarevalues

import "fmt"

type transformFn func(int) int

func main() {
	numbers := []int{1, 2, 3, 4}
	moreNumbers := []int{5, 6, 7, 8}
	doubled := transformNumbers(&numbers, double)
	tripled := transformNumbers(&numbers, triple)

	fmt.Println("Original numbers:", numbers)
	fmt.Println("Doubled numbers: ", doubled)
	fmt.Println("Tripled numbers: ", tripled)

	transformerFn1 := getTransformerFunction(&numbers)
	transformerFn2 := getTransformerFunction(&moreNumbers)

	transformedNumbers1 := transformNumbers(&numbers, transformerFn1)
	transformedNumbers2 := transformNumbers(&moreNumbers, transformerFn2)

	fmt.Println("Transformed numbers 1:", transformedNumbers1)
	fmt.Println("Transformed numbers 2:", transformedNumbers2)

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

func getTransformerFunction(numbers *[]int) transformFn {
	if (*numbers)[0] == 1 {
		return double
	} else {
		return triple
	}
}
