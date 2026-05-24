//--Summary:
//  Use functions to perform basic operations and print some
//  information to the terminal.
//
//--Requirements:
//* Write a function that accepts a person's name as a function
//  parameter and displays a greeting to that person.
//* Write a function that returns any message, and call it from within
//  fmt.Println()
//* Write a function to add 3 numbers together, supplied as arguments, and
//  return the answer
//* Write a function that returns any number
//* Write a function that returns any two numbers
//* Add three numbers together using any combination of the existing functions.
//  * Print the result
//* Call every function at least once

package main

import "fmt"

func greeting(yourName string) {
	fmt.Printf("Hello %v \n", yourName)
}

func printMessage(message string) {
	fmt.Printf("This is what you said: %v \n", message)
}

func addThree(firstNum, secondNum, thirdNum int) int {
	return firstNum + secondNum + thirdNum
}

func printNumber(num int) int {
	return num
}

func printTwoNumbers(numOne, numTwo int) (int, int) {
	return numOne, numTwo
}

func main() {
	greeting("Jose")

	printMessage("I will be fine")

	threeSum := addThree(1, 2, 3)
	fmt.Println("threeSum =", threeSum)

	numPrint := printNumber(5)
	fmt.Println("numPrint=", numPrint)

	numOne, numTwo := printTwoNumbers(1, 2)
	fmt.Println("Printed these two numbers:", numOne, numTwo)

	goodYear := printNumber(addThree(500, 500, 13) + addThree(500, 500, 13))
	fmt.Println("good year", goodYear)

}
