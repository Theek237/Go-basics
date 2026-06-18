package main

import "fmt"

func main() {
	//Untyped Constants
	const appName = "Go Basics"
	const pi = 3.14159

	//Typed Constants
	const maxPrice int = 100
	const discountedPrice float64 = 60.25

	fmt.Println("Application Name: ", appName)
	fmt.Println("Price: ", maxPrice)
	fmt.Println("Discounted Price: ", discountedPrice)

}
