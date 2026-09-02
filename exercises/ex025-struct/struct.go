package main;

import "fmt";

func main() {
	type Person struct {
		name string;
		age int;
	}

	person := Person{
		name: "Cláudio",
		age: 17,
	}

	fmt.Printf("I'm %s and i'm %d years old \n", person.name, person.age);
}
