package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

var members = map[string]string{
	"1": "Andy",
	"2": "Peter",
	"3": "Gabriella",
	"4": "Jordy",
}

func getMembers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(members)
}

func deleteMember(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	vars := mux.Vars(r)
	if _, ok := members[vars["id"]]; ok {
		w.WriteHeader(http.StatusOK)
		delete(members, vars["id"])
	} else {
		w.WriteHeader(http.StatusNotFound)
	}
	json.NewEncoder(w).Encode(members)
}
func main() {
	router := mux.NewRouter().StrictSlash(true)
	router.HandleFunc("/getMembers", getMembers).Methods("GET")
	router.HandleFunc("/member/{id}", deleteMember).Methods("DELETE")
	fmt.Println("LISTENING ON PORT 3000")
	http.ListenAndServe(":3000", router)
}
