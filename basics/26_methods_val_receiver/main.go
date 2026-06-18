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
	fmt.Println(u.Intro())
}

// val receiver means this method receives a copy of the User

func (u User) Intro() string {
	return fmt.Sprintf("Hi, im %s", u.Name)
}
