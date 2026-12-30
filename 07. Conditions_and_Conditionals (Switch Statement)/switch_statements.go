package main

import "fmt"

func main() {
	a := -2

	switch {
	case a <= 1:
		fmt.Println("one")
	case a < -1:
		fmt.Println("two")
	default:
		fmt.Println("default")
	}

	switch {
	case a < -1:
		fmt.Println("a is less than -1")
		fallthrough
	case a < 0:
		fmt.Println("a is less than 0")
		fallthrough
	case a < 1:
		fmt.Println("a is less than 1")
	}
}

// Notes
// - In Go, a switch statement is a multi-way conditional control structure used as a cleaner, more readable alternative to long if-else if chains.
// - Unlike languages, Go automatically breaks out of the switch block after a matching case finishes executing, so you do not need to write break statements at the end of every case.
// - The use of fallthrough in Go is when you want to evaluate the different cases and not just 'break' out of the one case that evaluates to be true.
