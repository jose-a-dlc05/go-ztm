//--Summary:
//  Create a program to calculate the area and perimeter
//  of a rectangle.
//
//--Requirements:
//* Create a rectangle structure containing a length and width field
//* Using functions, calculate the area and perimeter of a rectangle,
//  - Print the results to the terminal
//  - The functions must use the rectangle structure as the function parameter

//
//--Notes:
//* The area of a rectangle is length*width
//* The perimeter of a rectangle is the sum of the lengths of all sides

package main

import "fmt"

type Rectangle struct {
	length int
	width  int
}

func area(rect Rectangle) int {
	return rect.length * rect.width

}

func perimeter(rect Rectangle) int {
	return (rect.length * 2) + (rect.width * 2)

}

func printInfo(rect Rectangle) {
	fmt.Printf("The area of the rectangle with a length of %d and width of %d is: %d \n", rect.length, rect.width, area(rect))
	fmt.Printf("The perimeter of the rectangle with a length of %d and width of %d is: %d \n", rect.length, rect.width, perimeter(rect))
}

func main() {
	rectangle := Rectangle{
		length: 6,
		width:  2,
	}

	printInfo(rectangle)

	//* After performing the above requirements, double the size
	//  of the existing rectangle and repeat the calculations
	//  - Print the new results to the terminal

	rectangle.length *= 2
	rectangle.width *= 2

	printInfo(rectangle)

}
