package main

import "fmt"

func sumAll(numbers ...int) int {
	// In a Function Signature It's a "Packer" (Variadic)
	// "Take whatever individual ints they give me, and pack them into a slice called numbers"
	total := 0
	for _, currentValue := range numbers {
		total += currentValue
	}
	return total
}

func main() {
	sum := sumAll(1, 2, 3, 4, 5)
	fmt.Println("sum is ", sum)

	valuesSlice := []int{10, 20, 30}
	sliceSum := sumAll(valuesSlice...)
	// In a Function Call It's an "Unpacker" (Splat)
	// "Take this slice, unpack it, and feed the individual numbers into the function"
	fmt.Println("slice sum", sliceSum)
	fmt.Println(valuesSlice)

}
