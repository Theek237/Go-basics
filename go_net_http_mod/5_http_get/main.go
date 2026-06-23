package main

import (
	"fmt"
	"net/http"
)

func main() {
	url := "https://jsonplaceholder.typicode.com/todos"

	resp, err := http.Get(url)

	if err != nil {
		fmt.Println(err)
		return
	}

	defer resp.Body.Close()

	fmt.Println("status code:", resp.StatusCode)
	fmt.Println("status:", resp.Status)
	fmt.Println("resp:", resp)
	fmt.Println("resp.body:", resp.Body)

}
