//--Summary:
//  Create a program that can store a shopping list and print
//  out information about the list.
//
//--Requirements:
//* Using an array, create a shopping list with enough room
//  for 4 products
//  - Products must include the price and the name
//* Insert 3 products into the array
//* Print to the terminal:
//  - The last item on the list
//  - The total number of items
//  - The total cost of the items
//* Add a fourth product to the list and print out the
//  information again

package main

import "fmt"

type Product struct {
	name  string
	price float64
}

func printShoppingInfo(products [4]Product) {
	totalCost := 0.00
	totalItems := 0
	for i := 0; i < len(products); i++ {
		product := products[i]
		if product.name != "" {
			totalItems += 1
		}
		totalCost += product.price
	}

	fmt.Println("Last item on shopping list: ", products[totalItems-1].name)
	fmt.Println("Total # of items: ", totalItems)
	fmt.Println("Total cost of items: ", totalCost)
}

func main() {
	products := [4]Product{
		{name: "Tomatoes", price: 3.99},
		{name: "Meat", price: 27.99},
		{name: "Potatoes", price: 2.99},
	}

	printShoppingInfo(products)

	products[3] = Product{name: "Apples", price: 0.50}

	printShoppingInfo(products)
}
