package main

import (
	"fmt"
	"log"
	"strconv"
)

func main() {
	// val, err := something()
	// if err != nil {handle the err}

	if err := run(); err != nil {
		log.Fatal(err)
	}

}

func run() error {
	input := "1000"
	level, err := parseLevel(input)
	if err != nil {
		return err
	}

	fmt.Println("selected level is", level)
	return nil
}

func parseLevel(s string) (int, error) {
	// (value, error)
	// nil error -> success
	// non-nil error -> failure

	// pattern
	n, err := strconv.Atoi(s)

	if err != nil {
		return 0, fmt.Errorf("level must be a number")
	}

	if n < 1 || n > 5 {
		return 0, fmt.Errorf("level must be 1 and 5")
	}

	return n, nil // success
}
