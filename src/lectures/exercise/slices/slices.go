//--Summary:
//  Create a program to manage parts on an assembly line.
//
//--Requirements:
//* Using a slice, create an assembly line that contains type Part
//* Create a function to print out the contents of the assembly line
//* Perform the following:
//  - Create an assembly line having any three parts
//  - Add two new parts to the line
//  - Slice the assembly line so it contains only the two new parts
//  - Print out the contents of the assembly line at each step
//--Notes:
//* Your program output should list 3 parts, then 5 parts, then 2 parts

package main

import "fmt"

type Part string

func printAssemblyLine(parts []Part) {
	for i := 0; i < len(parts); i++ {
		itemNum := i + 1
		part := parts[i]
		fmt.Println(itemNum, part)
	}

}

func main() {
	assemblyLine := []Part{"trunk door", "hood", "driver door"}

	fmt.Println("New Parts Incoming...")
	printAssemblyLine(assemblyLine)

	assemblyLine = append(assemblyLine, "passenger door", "rear driver door")

	fmt.Println()
	fmt.Println("2 New Parts Incoming...")
	printAssemblyLine(assemblyLine)

	fmt.Println()
	fmt.Println(assemblyLine[0], "assembled")
	fmt.Println(assemblyLine[1], "assembled")
	fmt.Println(assemblyLine[2], "assembled")
	fmt.Println()

	fmt.Println("2 Parts Remaining...")
	assemblyLine = assemblyLine[3:]
	printAssemblyLine(assemblyLine)

}
