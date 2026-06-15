package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	// Register API endpoints
	mux.HandleFunc("/api/convert", ConvertHandler)

	log.Println("Server running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}