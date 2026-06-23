package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {
	url := "https://jsonplaceholder.typicode.com/todos"

	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("err", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Println(resp.Status)
		return
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("err", err)
		return
	}
	// fmt.Println("bodyBytes", bodyBytes)
	// fmt.Println("")
	bodyText := string(bodyBytes)
	// fmt.Println("bodyText:", bodyText)

	max := 250
	if len(bodyText) < max {
		max = len(bodyText)
	}
	fmt.Println("len(bodyText)", len(bodyText))
	fmt.Println("max", max)
	fmt.Println(bodyText[:max])

}
