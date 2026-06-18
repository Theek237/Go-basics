package main

import "fmt"

func main() {
	points := map[string]int{
		"a": 10,
		"b": 0, // valid value
	}

	fmt.Println("a", points["a"])
	fmt.Println("b", points["b"])
	fmt.Println("c", points["c"])

	/* this gives output as
	a 10
	b 0
	c 0
	even c is not in the list

	to solve this value,ok patten is used
	*/

	valB, okB := points["b"] // it will return two things, the value and , a boolean that says if the key is in the map or not
	fmt.Println("b", valB, okB)
	valC, okC := points["c"]
	fmt.Println("c", valC, okC)

	if val, ok := points["c"]; ok {
		fmt.Println("c is in the map. the value is :", val)
	} else {
		fmt.Println("c is not in the map.")
	}

	if val, ok := points["b"]; ok {
		fmt.Println("b is in the map. the value is :", val)
	} else {
		fmt.Println("b is not in the map.")
	}

	prices := map[string]int{
		"pen":    10,
		"pencil": 5,
		"eraser": 2,
	}

	total := 0
	for item, price := range prices {
		total = total + price
		fmt.Println("item : ", item, "| price : ", price)
	}
	fmt.Println("Total of all items ", total)

}
