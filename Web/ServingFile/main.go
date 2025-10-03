package main

import (
	"fmt"
	"net/http"
)

// func showPage(w http.ResponseWriter, r http.Request) {
// 	http.ServeFile(w, r)
// }

func main() {
	fileServer := http.FileServer(http.Dir("./static"))
	http.Handle("/", fileServer)
	fmt.Println("LISTENING ON PORT 3000...")
	http.ListenAndServe(":3000", nil)
}
