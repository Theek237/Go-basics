package main

import (
	"fmt"
)

func main() {
	views1 := 1000
	views2 := 2501
	totalViews := views1 + views2
	fmt.Println("Total views : ", totalViews)

	likes := 10
	likes++
	likes++
	likes--
	fmt.Println("Likes : ", likes)

	avgViews := totalViews / 2
	fmt.Println("Average views : ", avgViews)

}
