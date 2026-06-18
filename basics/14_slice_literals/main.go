package main

import "fmt"

func main() {
	// Most common collection type
	// Dynamic - can grow
	// []type{...}

	results := []string{"name1", "name2", "name3"}

	fmt.Println(results)

	names := []string{"Theekshana", "Tishen"}

	fmt.Println(names[0])
	fmt.Println(names)
	fmt.Println(len(names))
	fmt.Println(names[len(names)-1])

	names[1] = "Alahakoon"
	fmt.Println(names)

	var nums []int
	fmt.Println(nums)
	fmt.Println(len(nums))

	nums = append(nums, 1)
	nums = append(nums, 2)

	fmt.Println(nums)
	fmt.Println(len(nums))

	nums = append(nums, 3, 4, 5)

	fmt.Println(nums)
	fmt.Println(len(nums))

}
