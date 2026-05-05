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
	fmt.Println("Featured Length:", len(featuredPrices), cap(featuredPrices))
	fmt.Println("Highlited Length:", len(highlitedPrices), cap(highlitedPrices))

	highlitedPrices = highlitedPrices[:3]
	fmt.Println("Highlited Length after reslicing:", len(highlitedPrices), cap(highlitedPrices))

	// Dynamic Slices
	fmt.Println("------Dynamic Slices------")
	dynamicPrices := []float64{12.99, 8.99}
	fmt.Println("Dynamic Prices:", dynamicPrices)
	dynamicPrices = append(dynamicPrices, 5.99)
	fmt.Println("Updated Prices:", dynamicPrices)

	// Time to practice!
	fmt.Println("------Time to practice!------")

	// 1) Create a new array (!) that contains three hobbies you have
	// 		Output (print) that array in the command line.

	// 2) Also output more data about that array:
	//		- The first element (standalone)
	//		- The second and third element combined as a new list

	// 3) Create a slice based on the first element that contains
	//		the first and second elements.
	//		Create that slice in two different ways (i.e. create two slices in the end)

	// 4) Re-slice the slice from (3) and change it to contain the second
	//		and last element of the original array.

	// 5) Create a "dynamic array" that contains your course goals (at least 2 goals)

	// 6) Set the second goal to a different one AND then add a third goal to that existing dynamic array

	// 7) Bonus: Create a "Product" struct with title, id, price and create a
	//		dynamic list of products (at least 2 products).
	//		Then add a third product to the existing list of products.

	// *****************SOLUTIONS*****************

	// 1)
	hobbies := [3]string{"Cooking", "Traveling", "Photography"}
	fmt.Println("Hobbies:", hobbies)

	// 2)
	fmt.Println("First hobby:", hobbies[0])
	fmt.Println("Second and third hobbies:", hobbies[1:3])

	// 3)
	mainHobbies := hobbies[:2] // alternatively: mainHobbies := hobbies[0:2]
	fmt.Println("Slice 1:", mainHobbies)

	// 4)
	mainHobbies = mainHobbies[1:3] //  alternatively: mainHobbies = hobbies[1:]
	fmt.Println("Updated Slice 1:", mainHobbies)

	// 5)
	courseGoals := []string{"Learn Go", "Build a project"}
	fmt.Println("Course Goals:", courseGoals)

	// 6)
	courseGoals[1] = "Create a web application"
	courseGoals = append(courseGoals, "Master Go concurrency")
	fmt.Println("Updated Course Goals:", courseGoals)

	// 7)
	product1 := Product{title: "Book", id: "1", price: 10.99}
	product2 := Product{title: "Pen", id: "2", price: 9.99}
	//Alternatively: products := []Product{
	// 	{"Book", "1", 10.99},
	// 	{"Pen", "2", 9.99},
	// }
	products := []Product{product1, product2}
	products = append(products, Product{title: "Notebook", id: "3", price: 3.49})
	fmt.Println("Products:", products)


	// Unpacking list values
	fmt.Println("------Unpacking------")
	duplicatedProducts :=append(products, products...)
	fmt.Println("Duplicated Products:", duplicatedProducts)
	// Alternatively:
	// dupProducts := make([]Product, len(products))
	// copy(dupProducts, products)
	// fmt.Println("Duplicated Products:", dupProducts)


}
