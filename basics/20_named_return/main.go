package main

import "fmt"

func calculate(a int, b int) (sum int, product int) {
	sum = a + b
	product = a * b
	return
}

func main() {
	s, p := calculate(10, 20)
	fmt.Println("sum is", s)
	fmt.Println("product is", p)
}
