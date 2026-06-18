package main

import (
	"fmt"
	"go-module/internal/greet"
)

func main() {
	res := greet.Hello("theekshana")
	fmt.Println(res)
}
