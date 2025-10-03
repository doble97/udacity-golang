package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

var dictionary = map[string]string{
	"Go":     "Programming language Go",
	"Gopher": "A software engineer who builds with Go",
	"Golang": "Another name for Go",
}

func getDictionary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dictionary)
}

func main() {
	http.HandleFunc("/", getDictionary)
	fmt.Println("Server on port 3000")
	http.ListenAndServe(":3000", nil)
}
