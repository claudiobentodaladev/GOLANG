package main;

import "fmt";

func main()  {
	var name string;

	fmt.Printf("Insert your name: ");
	fmt.Scanf("%s", &name);


	fmt.Printf("Your name is %s\n", name);
}