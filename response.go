package main

import (
	"encoding/json"
	"net/http"
)

// writeJSON is the single place that writes JSON out to the client.
// Using one helper everywhere avoids the classic mistake of forgetting
// the Content-Type header or double-calling WriteHeader.
func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, ErrorResponse{Error: message})
}
