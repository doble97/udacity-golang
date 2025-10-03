package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

var cityPopulations = map[string]uint32{
	"Tokyo":       37435191,
	"Delhi":       29399141,
	"Shanghai":    26317104,
	"Sao Paulo":   21846507,
	"Mexico City": 21671908,
}

func index(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "text/html; charset=utf-8")
	for key, value := range cityPopulations {
		// fmt.Fprintf(w, "<h2>"+key+": "+strconv.Itoa(int(value))+"</h2>\n")
		fmt.Fprintf(w, "<h2>%s: %d</h2>", key, value)
	}
}

func citiesJson(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(cityPopulations)
}

func main() {
	http.HandleFunc("/", index)
	http.HandleFunc("/cities", citiesJson)
	fmt.Println("LISTENING ON PORT 3000...")
	http.ListenAndServe(":3000", nil)
}
