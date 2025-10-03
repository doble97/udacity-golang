package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gorilla/mux"
)

var dictionary = map[string]string{
	"Go":     "A programming language created by Google",
	"Gopher": "A software engineer who builds with Go",
	"Golang": "Another name for Go",
}

func getDictionary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dictionary)
}

func create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	var newEntry map[string]string
	//read request body
	// reqBody, _ := ioutil.ReadAll(r.Body)
	reqBody, _ := io.ReadAll(r.Body)
	json.Unmarshal(reqBody, &newEntry)
	for key, value := range newEntry {
		if _, ok := dictionary[key]; ok {
			w.WriteHeader(http.StatusConflict)
		} else {
			dictionary[key] = value
			w.WriteHeader(http.StatusCreated)
		}
	}
	json.NewEncoder(w).Encode(dictionary)
}
func main() {
	// router := mux.NewRouter()
	router := mux.NewRouter()
	router.HandleFunc("/dictionary", getDictionary).Methods("GET")
	router.HandleFunc("/dictionary", create).Methods("POST")
	fmt.Println("LISTENING ON PORT 3000...")
	http.ListenAndServe(":3000", router)
}
