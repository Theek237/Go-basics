package main

import "fmt"

func main() {
	//make([]T,len,cap)
	scores := make([]int, 0, 5)
	fmt.Println(scores, len(scores), cap(scores))
	scores = append(scores, 100)
	fmt.Println(scores, len(scores), cap(scores))
	scores = append(scores, 75, 52, 90)
	fmt.Println(scores, len(scores), cap(scores))

	scores = append(scores, 30)
	fmt.Println(scores, len(scores), cap(scores))

	scores = append(scores, 20) // Grow the capacity to 10
	fmt.Println(scores, len(scores), cap(scores))

	// Append slice with another slice
	todos := []string{"learn go", "learn react"}

	more := []string{"learn next"}

	todos = append(todos, more...)
	fmt.Println(todos)

}
