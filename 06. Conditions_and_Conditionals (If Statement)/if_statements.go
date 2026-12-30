package main

import "fmt"

func main() {
	x := uint(8)
	y := 9
	z := int(x) < y

	fmt.Println(z)

	m := 2
	if m < 2 {
		fmt.Println("skip")
	} else if m == 2 {
		fmt.Println("run")
	} else {
		fmt.Println("cancel")
	}
}

// Notes
// - Conditionals are operations that either evaluate to a true or false.
// - In Go, we have <, >, <=, >=, == and !=. We don't have the === or !== since in Go, we are statically typed and trying to compare different types won't work anyways.
// - For the logical operators, we have || (or), && (and) and ! (not)
// - Notice that in Go, for the conditionals, we don't make use of parenthesis in the if statement. However, the body is put in the {}.
