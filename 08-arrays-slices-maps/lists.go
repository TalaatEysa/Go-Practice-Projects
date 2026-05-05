package main

import "fmt"

type Product struct {
	title string
	id    string
	price float64
}

func main() {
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
}
