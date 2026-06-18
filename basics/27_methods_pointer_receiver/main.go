package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {
	u := User{
		Name: "Theekshana",
		Age:  23,
	}
	fmt.Println("Before", u.Age)
	u.BirthDay()
	fmt.Println("After:", u.Age)
}

// pointer receiver
func (u *User) BirthDay() {
	u.Age++
}
