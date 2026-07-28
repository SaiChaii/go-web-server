package main

import (
	"fmt"
	"net/http"
)

func main() {
	// 1. Create a new router (ServeMux)
	mux := http.NewServeMux()

	// 2. Define routes (Go 1.22+ syntax supports "METHOD /path")
	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("GET /books/{id}", handleGetBook)

	// 3. Start the HTTP server
	fmt.Println("Server running on http://localhost:8080...")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		fmt.Printf("Server failed: %v\n", err)
	}
}

// Handler 1: Simple health check
func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// Handler 2: Reading URL Path Parameters & returning JSON
func handleGetBook(w http.ResponseWriter, r *http.Request) {
	// Extract parameter directly using r.PathValue
	bookID := r.PathValue("id")

	// Set headers
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Write response back
	fmt.Fprintf(w, `{"id": "%s", "title": "Go Web Development"}`, bookID)
}