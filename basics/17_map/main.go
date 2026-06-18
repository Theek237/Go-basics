package main

import "fmt"

func main() {
	// map[keyType]valueType
	ages := map[string]int{
		"name1": 18,
		"name2": 21,
		"name3": 24,
	}

	fmt.Println(ages)
	fmt.Println(len(ages))
	fmt.Println(ages["name1"])

	// Create empty Map
	// make(map[K]V)
	var scores map[string]int

	fmt.Println(scores) // nil map
	fmt.Println(scores["a"])

	var marks map[string]int
	marks = make(map[string]int)
	marks["Math"] = 85

	// marks := make(map[string]int)

	fmt.Println(marks["Math"])
	fmt.Println(marks)

	user := map[string]string{
		"name": "theekshana",
		"city": "galle",
	}

	fmt.Println(user)
	fmt.Println(user["name"])

	delete(user, "name")
	fmt.Println("user ", user)

}
