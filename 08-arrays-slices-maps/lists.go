package main

import "fmt"

type Product struct {
	title string
	id    string
	price float64
}

func main() {
	// Arrays
	var productName [4]string
	productName[0] = "Book"
	productName[1] = "Pen"
	productName[2] = "Notebook"
	productName[3] = "Pencil"

	prices := [4]float64{10.99, 9.99, 3.49, 15.0}

	fmt.Println(prices)
	fmt.Println(prices[1])
	fmt.Println(productName)
	fmt.Println(productName[2])

	// Slices
	featuredPrices := prices[1:]
	fmt.Println("Featured prices:", featuredPrices)
	highlitedPrices := featuredPrices[:1]
	fmt.Println("Highlited prices:", highlitedPrices)

	// Deep Dive: Slices are references to the underlying array. Modifying the slice will affect the original array.
	fmt.Println("------Deep Dive------")
	featuredPrices[0] = 199.99
	fmt.Println(featuredPrices)
	fmt.Println(prices)
	fmt.Println(featuredPrices)

	// Length and Capacity of Slices
	fmt.Println("Featured Length:",len(featuredPrices), cap(featuredPrices))
	fmt.Println("Highlited Length:",len(highlitedPrices), cap(highlitedPrices))
	
	highlitedPrices = highlitedPrices[:3]
	fmt.Println("Highlited Length after reslicing:",len(highlitedPrices), cap(highlitedPrices))

	// Dynamic Slices
	fmt.Println("------Dynamic Slices------")
	dynamicPrices := []float64{12.99, 8.99}
	fmt.Println("Dynamic Prices:", dynamicPrices)
	dynamicPrices = append(dynamicPrices, 5.99)
	fmt.Println("Updated Prices:", dynamicPrices)

}
