package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type CatFactResponse struct {
	Fact   string `json:"fact"`
	Length int    `json:"length"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(data)
}

func fetchCatFact() (CatFactResponse, error) {
	url := "https://catfact.ninja/fact"
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("error fetching", err)
		return CatFactResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Println("status code :", resp.StatusCode)
		return CatFactResponse{}, fmt.Errorf("API did not return 200 OK")
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return CatFactResponse{}, err
	}
	var data CatFactResponse

	if err := json.Unmarshal(bodyBytes, &data); err != nil {
		return CatFactResponse{}, err
	}
	return data, nil

}

func externalHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{
			"ok":    false,
			"error": "only get method is allowed",
		})
		return
	}

	data, err := fetchCatFact()
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{
			"ok":    false,
			"error": "Failed",
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"data":      data,
		"timestamp": time.Now().UTC(),
	})

}

func main() {

	http.HandleFunc("/external", externalHandler)
	err := http.ListenAndServe(":5000", nil)
	if err != nil {
		fmt.Println("error :", err)
		return
	}
}
