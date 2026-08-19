package main;

import "fmt";

func main() {
	var feet float64;

	fmt.Printf("Feet to meters: ");
	fmt.Scanf("%f", &feet);

	meters:= feet * 0.3048;
	
	fmt.Printf("Meters: %.4f \n", meters);
}

