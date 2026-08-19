package main;

import "fmt";

func main()  {
	var fahrenheit float64;

	fmt.Printf("Convert \"Fahrenheit\" to \"Celcius\": ");
	fmt.Scanf("%f", &fahrenheit);

	celsius:= (fahrenheit - 32) * 5/9;

	fmt.Printf("Fahrenheit: %.2f -> Celcius: %.2f \n", fahrenheit, celsius);
}
