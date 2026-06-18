package main

import "fmt"

func main() {
	views := []int{200, 312, 34234, 23}

	// for range
	total := 0
	for i, v := range views { //index,value
		fmt.Println("day ", i, "views", v)
		total = total + v
	}
	fmt.Println("total ", total)

}
