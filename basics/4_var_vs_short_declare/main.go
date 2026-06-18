package main

import "fmt"

func main() {
	var fName string = "Theekshana"
	var lName = "Tishen" //inferred to string

	age := 23 // short variable declaration

	height, weight, city := 163, 55, "matara" // multiple short variable declaration

	fmt.Println("First name :", fName)
	fmt.Println("Last Name :", lName)
	fmt.Println("Age :", age)
	fmt.Println("Height :", height)
	fmt.Println("Weight :", weight)
	fmt.Println("City :", city)

}
