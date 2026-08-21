package main

import "fmt"

func main() {
	var number int64

	fmt.Printf("Insert a number: ");
	fmt.Scanf("%d", &number)

	switch number {
		case 0: 
			fmt.Printf("Zero")
		case 1: 
			fmt.Printf("One")
		case 2: 
			fmt.Printf("Two")
		case 3: 
			fmt.Printf("Three")
		case 4: 
			fmt.Printf("Four")
		case 5: 
			fmt.Printf("five")
		default:
			fmt.Printf("Unknow number")
	}

	fmt.Printf("\n")
}