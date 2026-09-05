package main

import "fmt"

func introducing(name string, age int) {
	fmt.Printf("My name is %s and i'm %d years old. \n", name, age);	
}

func main() {
	introducing("Cláudio", 17);

	introducing("Euclides", 29);
}