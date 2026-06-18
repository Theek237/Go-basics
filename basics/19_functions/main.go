package main

import "fmt"

func add(num1 int, num2 int) int {
	return num1 + num2
}

// multiple returns
func sumandproduct(a int, b int) (int, int) {
	sum := a + b
	product := a * b

	return sum, product
}

func main() {
	ans := add(10, 20)
	fmt.Println(ans)

	s, p := sumandproduct(10, 20)
	fmt.Println("sum is ", s)
	fmt.Println("product is", p)

	onlySum, _ := sumandproduct(82, 28)
	fmt.Println("sum is ", onlySum)

}
