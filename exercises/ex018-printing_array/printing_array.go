package main

import "fmt"

func main() {
	var ages [3]int;

	ages[0] = 13;
	ages[1] = 15;
	ages[2] = 17;
	
	for i:= 0; i < len(ages); i++ {
		fmt.Printf("Each number: %d \n", ages[i])
	}
}