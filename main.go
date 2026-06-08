package main

import (
	"log"
	"net/http"
	"time"
)

// httpClient is shared across all Ollama calls with a generous timeout.
var httpClient = &http.Client{
	Timeout: 60 * time.Second,
}

func main() {
	log.Println("Starting CoolCalc AI Demo...")

	warmupModel()

	http.Handle("/", http.FileServer(http.Dir("./static")))
	http.HandleFunc("/api/chat", chatHandler)

	log.Println("Server listening on http://localhost:8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}