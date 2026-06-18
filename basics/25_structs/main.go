package main

import "fmt"

// struct groups related fields in to one type

type User struct {
	ID    int
	Name  string
	Email string
	Age   int
}

func main() {
	u1 := User{
		ID:    1,
		Name:  "Theekshana",
		Email: "theek237@gmail.com",
		Age:   23,
	}

	fmt.Println(u1)
	fmt.Println(u1.ID)
	fmt.Println(u1.Name)
	fmt.Println(u1.Email)
	fmt.Println(u1.Age)

	u1.Age = 25 // struct fields are mutable by default
	fmt.Println("new age:", u1.Age)

	u2 := User{
		ID:   2,
		Name: "Tishen",
	}

	fmt.Println("Partial User:", u2)
}
