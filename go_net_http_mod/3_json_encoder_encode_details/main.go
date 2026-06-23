package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func sucessHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	res := map[string]any{
		"ok":       true,
		"msg":      "JSON encode successfull",
		"datetime": time.Now().UTC(),
	}

	_ = json.NewEncoder(w).Encode(res)

}

func main() {

	http.HandleFunc("/ok", sucessHandler)

	err := http.ListenAndServe(":5000", nil)
	fmt.Println(err)
}
