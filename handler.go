package main

import (
	"encoding/json"
	"net/http"
)

type Response struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	response := Response{
		Message: "Welcome to Go Middleware Example",
		Status:  "success",
	}

	json.NewEncoder(w).Encode(response)
}

func AboutHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	response := Response{
		Message: "This is the About API",
		Status:  "success",
	}

	json.NewEncoder(w).Encode(response)
}