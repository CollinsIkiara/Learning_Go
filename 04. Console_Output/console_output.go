package main

import "fmt"

func main() {
	x := false
	y := 7
	z := 7.23546849646
	a := "hello"
	b := fmt.Sprintf("\"%10.2f%%", z) // Allows us to create a string without printing it.
	fmt.Println("hello", x, 2)        // Println automatically creates spaces between the variables as well as exists with a new line (/n)
	fmt.Printf("%T\n", x)             // Printf formats according to the format specifier. This one prints out the type to the console output
	fmt.Printf("%v\n", x)             // This one prints out the value.
	fmt.Printf("%b\n", y)             // This prints out the binary representation of a value.
	fmt.Printf("%e\n", z)             // This prints out the scientific notation of a value.
	fmt.Printf("%f\n", z)             // This prints out the floating point of a value.
	fmt.Printf("%s\n", a)             // This prints out the string representation of a value.
	fmt.Printf("%.2f\n", z)           // This formats to extract accurate to 2 decimal places for my float value.
	fmt.Printf("%10.2f\n", z)         // This adds 10 spacing to our previously rounded float value.
	fmt.Printf("%10.2f%%\n", z)       // This adds percentage by adding a double % to our previously rounded and spaced float value.
	fmt.Printf("\"%10.2f%%\n", z)     // This adds quotation marks by adding a \ when you introduce new ""
	fmt.Println(b, b, b)              // Here's where we finally print out the value of b, where we made it into a string using Sprintf
}

// Notes
// - For Printf, we have to manually add \n for the first argument (the format specifier) for us to go to a new line. In Println, that comes built-in.
