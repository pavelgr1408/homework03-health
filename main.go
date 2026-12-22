package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// Adapted from Food Platform pkg/httpx/health.go.
func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "OK"})
}

func routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("GET /health/{$}", health)
	return mux
}

func main() {
	server := &http.Server{Addr: ":8000", Handler: routes(), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
