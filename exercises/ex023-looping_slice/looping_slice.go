package main

import "fmt"

func main() {
	fruits := []string{"Banana", "Mango", "Orange", "apple", "pineapple"};

	for i, fruit := range fruits {
		fmt.Println(i, fruit);
	}
}
