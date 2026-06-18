package main

import "fmt"

func main() {
	// store the memory address of any value

	// &x -> address of x (makes a pointer)
	// *x -> value at address x (dereferencing)

	// why we use pointers
	// 1. Modifying the original value
	// 2. Efficient memory usage
	// 3. passing values to functions

	score := 10
	fmt.Println("before:", score)

	addScore(&score)
	fmt.Println("after :", score)

}

func addScore(score *int) {
	*score = *score + 10
}
