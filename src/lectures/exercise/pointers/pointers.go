//--Summary:
//  Create a program that can activate and deactivate security tags
//  on products.
//
//--Requirements:
//* Create a structure to store items and their security tag state
//  - Security tags have two states: active (true) and inactive (false)
//* Create functions to activate and deactivate security tags using pointers
//* Create a checkout() function which can deactivate all tags in a slice
//* Perform the following:
//  - Create at least 4 items, all with active security tags
//  - Store them in a slice or array
//  - Deactivate any one security tag in the array/slice
//  - Call the checkout() function to deactivate all tags
//  - Print out the array/slice after each change

package main

import "fmt"

const (
	Active   = true
	Inactive = false
)

type SecurityTag bool
type StoreItem struct {
	item string
	tag  SecurityTag
}

func activate(tag *SecurityTag) {
	*tag = Active
}

func deactivate(tag *SecurityTag) {
	*tag = Inactive
}

func checkout(storeItems []StoreItem) {
	for i := 0; i < len(storeItems); i++ {
		deactivate(&storeItems[i].tag)
	}
	fmt.Println("all tags deactivated")
}

func main() {
	storeItems := []StoreItem{
		{item: "Shirt", tag: Active},
		{item: "Pants", tag: Active},
		{item: "Belt", tag: Active},
		{item: "Shoes", tag: Active},
	}
	fmt.Println("Items:\n", storeItems)

	deactivate(&storeItems[1].tag)

	fmt.Println("Items:\n", storeItems)

	checkout(storeItems)

	fmt.Println("Items:\n", storeItems)
}
