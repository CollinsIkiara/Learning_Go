package main

import "fmt"

func main() {
	x := 2
	y := -2
	a := uint(2)
	b := int(-2)

	// We can use the %T verb and Printf to print the type of a variable.
	fmt.Printf("%T\n", x)
	fmt.Printf("%T\n", y)
	fmt.Printf("%T\n", a)
	fmt.Printf("%T\n", b)
}

// Notes
// - For variables x and y, we used the short variable declaration syntax (:=) to declare and initialize them.
// - For variables a and b, we explicitly specified their types (uint and int) during declaration, using typecasting.
