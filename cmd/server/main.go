package main

import (
	"log"
	"net/http"
)

func main() {
	// Serve files from the current directory, allowing access to features.json
	fs := http.FileServer(http.Dir("."))

	// Add CORS headers to allow browser fetching from different origins/ports
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if r.Method == "OPTIONS" {
			return
		}
		fs.ServeHTTP(w, r)
	})

	log.Println("Server starting on :8085...")
	log.Fatal(http.ListenAndServe(":8085", nil))
}
