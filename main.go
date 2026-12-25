// The root directory is called main
package main

import (
	"fmt"
	"net/http"
)

func main() {
	//fmt.Println("Web Server")

	//
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello HTTP")
	})

	http.ListenAndServe(":8080", nil)
}
