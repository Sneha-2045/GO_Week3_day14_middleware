package main

import (
	"log"
	"net/http"
)

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("/", HomeHandler)
	mux.HandleFunc("/about", AboutHandler)

	log.Println("Server started on :8080")

	err := http.ListenAndServe(
		":8080",
		LoggingMiddleware(mux),
	)

	if err != nil {
		log.Fatal(err)
	}
}