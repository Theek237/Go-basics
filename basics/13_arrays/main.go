package main

import "fmt"

func main() {

	// Arrays are Fixed sized in Go

	var marks [3]int

	marks[0] = 85
	marks[1] = 92
	marks[2] = 78

	fmt.Println(marks)

	// Array literal
	prices := [4]float64{10.0, 20.0, 30.0, 40.0}
	fmt.Println(prices)

	// Array length
	fmt.Println("Length of price array: ", len(prices))

}
