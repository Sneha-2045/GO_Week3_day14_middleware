package main

import (
	"log"
	"net/http"
	"time"
)

// Logging middleware
func LoggingMiddleware(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		start := time.Now()

		log.Println("------------------------------------")
		log.Printf("Method : %s\n", r.Method)
		log.Printf("Path   : %s\n", r.URL.Path)
		log.Printf("Remote : %s\n", r.RemoteAddr)

		next.ServeHTTP(w, r)

		log.Printf("Completed in %v\n", time.Since(start))
		log.Println("------------------------------------")
	})
}