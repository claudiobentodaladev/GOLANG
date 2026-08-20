package main;

import "fmt";

func main() {
	var number int64;

	fmt.Printf("Type a number: ");
	fmt.Scanf("%d", &number);

	if number % 2 == 0 {
		fmt.Printf("%d is even number \n", number);
	} else {
		fmt.Printf("%d is odd number \n", number);
	}
}
