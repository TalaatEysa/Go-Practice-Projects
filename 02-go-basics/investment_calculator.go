package main

import (
	"fmt"
	"math"
)

func main() {
	const inflationRate = 2.5
	var investmentAmount float64
	var years float64
	expectedReturnRate := 5.5

	// fmt.Print("Investment Amount: ")
	outputText("Investment Amount: ")
	fmt.Scan(&investmentAmount)

	// fmt.Print("Expected Return Rate: ")
	outputText("Expected Return Rate: ")
	fmt.Scan(&expectedReturnRate)

	// fmt.Print("Years: ")
	outputText("Years: ")
	fmt.Scan(&years)

	futureValue := investmentAmount * math.Pow(1+expectedReturnRate/100, years)
	futureRealValue := futureValue / math.Pow(1+inflationRate/100, years)

	// fmt.Println("Future Value:", futureValue)
	// fmt.Printf("Future Value: %v\n", futureValue)
	// fmt.Println("Future Real Value:", futureRealValue)
	// fmt.Printf("Future Real Value: %v\n", futureRealValue)
	// fmt.Printf("Future Real Value: %.0f\nFuture Real Value: %.2f\n", futureRealValue, futureRealValue)

	// Formatted strings
	// formattedFv := fmt.Sprintf("Future Value: %.1f\n", futureValue)
	// formattedFrV := fmt.Sprintf("Future Real Value: %.1f\n", futureRealValue)
	// fmt.Print(formattedFv)
	// fmt.Print(formattedFrV)

	// Multiline formatted string
	fmt.Printf(`Future Value: %.1f
	Future Real Value: %.1f`, futureValue, futureRealValue)
}

func outputText(text string)  {
	fmt.Print(text)
}
