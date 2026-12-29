package main

import (
	"fmt"
	"math"
	"strconv" // package for performing string conversions
)

func main() {
	x := uint8(7)
	y := 1000
	z := int(x) + y

	a := 7
	b := 1000
	c := float64(b) / float64(a)

	f := "hi"
	g := 2
	h := f + fmt.Sprint(g)

	m := "1234"
	n, err := strconv.Atoi(m) // Atoi is the built-in function that converts a string into an integer and return any error if present, or <nil> if none exists.
	fmt.Println(n, err)

	o := "1234"
	p, err := strconv.ParseInt(o, 10, 0) // Parseint can also be used to convert strings to integers. It takes in the string value, the base (i.e. base10, base2 etc.), as well as the bit size as arguments. If the bit size is 0, it defaults to type int.
	fmt.Println(p, err)

	fmt.Println(z)
	fmt.Println(c)
	fmt.Println(h)
	fmt.Println(math.Pow(4, 2)) // This is how you perform an exponent in Go. By making use of the math package.
}

// Notes
// - In Go, we have +, -, *, /, ++, --, %, as the common operatots we know. The exponent operator (**) is a bit different.
// - When trying to add operands of different types, you need to do the conversion on the smaller operand on the right-side of the operation to be the same type as on the left-side, so that you don't lose information in what is called an overflow.
// - When dividing, I need to make both operands on the right-side the same type, if I am to get decimals/floating point. Otherwise, it will only print out the integer value.
// - String concatenation works normally as in other languages. However, when I want to concantenate operands of different types, I have to convert it to a string using fmt.Sprint(). Otherwise you'll only get the ASCII representation and not the literal string.
// - The math package also has other regular built-in functions such max, min etc.
