package main;

import "fmt";

func main()  {
	for i := 0; i < 3; i++ {
		fmt.Printf("For loop: %d \t", i);
	}

	fmt.Printf("\n");

	j := 0;
	for j < 3{
		fmt.Printf("For loop like while: %d \t", j);
		j++;
	}

	fmt.Printf("\n");
}