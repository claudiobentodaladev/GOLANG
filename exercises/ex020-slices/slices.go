package main

import "fmt"

func main() {
	numbers := []int{10, 20, 30, 40, 50};

	fmt.Printf("%d \nLength: %d \n", numbers, len(numbers));

	numbers = append(numbers, 60);
	
	fmt.Printf("%d \nLength: %d \n", numbers, len(numbers));
}
