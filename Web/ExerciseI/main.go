package main

import (
	"fmt"
	"net/http"
)

var cities = []string{"Tokyo", "Delhi", "Shanghai", "Sao Paulo", "Mexico City"}

func index(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello world :)")
}

func cityList(w http.ResponseWriter, r *http.Request) {
	for _, value := range cities {
		fmt.Fprintf(w, value+"\n")
	}
}
func main() {
	// TODO
	http.HandleFunc("/", index)
	http.HandleFunc("/cities", cityList)
	http.ListenAndServe(":3000", nil)
}
