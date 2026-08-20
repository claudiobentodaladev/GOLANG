package main

import "fmt"

func main() {
     for i:= 1; i <= 10; i++ {
		if i % 2 == 0 {
			fmt.Printf("%d is even number \n", i);
		} else {
			fmt.Printf("%d is odd number \n", i);
		}
	 }
}