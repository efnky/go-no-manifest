package main

import (
	"fmt"
	"net/http"
	"os"
)

// No go.mod (legacy GOPATH / hand-managed): komuta has no Go manifest to detect.
func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "go-no-manifest up on :%s\n", port)
	})
	fmt.Println("Listening on :" + port)
	http.ListenAndServe(":"+port, nil)
}
