package main

import (
	"fmt"
	"net/http"
)

func index(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello world :)")
}

func contact(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "<h1>Contacts</h1>")
}
func main() {
	http.HandleFunc("/", index)
	http.HandleFunc("/contacts", contact)
	http.ListenAndServe(":3000", nil)
}
