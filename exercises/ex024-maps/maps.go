package main

import "fmt"

func main() {
	person := map[string]string{
		"name": "Claudio",
		"nacionality": "Angolan",
	}

	fmt.Println(person["name"]);
	fmt.Println(person);
}
