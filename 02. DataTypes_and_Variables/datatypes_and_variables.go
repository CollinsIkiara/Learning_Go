package main

import "fmt"

func main() {
	var x uint = 2 // defaults to either uint32 or uint64
	var y int = -2 // defaults to either int32 or int64
	var z float64 = 2.3
	var a bool = true
	var b string = "hello"

	fmt.Println(x, y, z, a, b)

}

// Notes:
// - uint is an unsigned integer type
// - int is a signed integer type
// - float64 is a 64-bit floating-point type
// - bool is a boolean type
// - string is a sequence of characters
// - we have used explicit type declarations for all variables, but we could have used the short declaration operator (:=) to let Go infer the types automatically.
// - we used var keyword instead of const keyword because we want to declare variables that can change their values later in the program.
