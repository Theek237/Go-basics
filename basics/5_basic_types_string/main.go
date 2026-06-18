package main

import (
	"fmt"
	"strings"
)

func main() {
	firstName := "Theekshana"
	lastName := "Tishen"

	fullName := firstName + " " + lastName
	fmt.Println("Full name: ", fullName)

	fmt.Println("FULL NAME: ", strings.ToUpper(fullName))
}
