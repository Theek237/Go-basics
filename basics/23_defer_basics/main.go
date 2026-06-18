package main

import (
	"errors"
	"fmt"
)

func main() {

	fmt.Println("Case 1: success")
	if err := doWork(true); err != nil {
		fmt.Println("error:", err)
	}
	fmt.Println()

	fmt.Println("Case 2: failure")
	if err := doWork(false); err != nil {
		fmt.Println("error:", err)
	}

}

func doWork(success bool) error {

	fmt.Println("Start: Resource Acquired")

	// this differ will gurantee this runs at the end of the function regardless of success or failure
	defer fmt.Println("Cleanup: Resource Released")

	if !success {
		return errors.New("Something Went Wrong. Early Return")
	}

	fmt.Println("Work: doing something")
	fmt.Println("Work: this work is done")

	return nil

}
