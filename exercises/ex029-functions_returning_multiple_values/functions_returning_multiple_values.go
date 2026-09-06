package main

import "fmt"

func myself() (string, int)  {
	return "Claudio", 17;
}

func main() {
	name, age := myself();

	fmt.Printf("Hello, my name is %s and i'm %d years old! \n", name, age);
}