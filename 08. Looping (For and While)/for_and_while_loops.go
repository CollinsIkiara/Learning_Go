package main

import "fmt"

func main() {
	for idx := 0; idx < 10; idx++ {
		fmt.Println(idx)
	}

	a := 1
	// Below is how we implement a while loop, using a for loop syntax.
	for a < 10 {
		fmt.Println("loop")
		a++
	}

	str := "hello world"
	for _, char := range str { // The underscore (_) is passed instead of the index (i), if we don't want the range to return an index.
		fmt.Printf("%c", char) // Prints out actual character in the string.
	}
}

// Notes
// - In Go, we separate our arguments in a for loop, with ;
// - In Go, we don't have a while loop as a keyword. Instead, we use the for loop syntax to create a while loop.
// - Looping over strings in Go is slightly more complicated. We don't implement your standard for loop, instead we use the range (not increment), so that we deal with special characters.
// - In Go, strings are immutable slices of bytes, not arrays of characters. Using a standard for loop with an index (str[i]) reads one byte at a time, which breaks multi-byte characters like emojis, accented letters, or non-Latin scripts.
