package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

func (s *Server) handleError(w http.ResponseWriter, status int, message string, err error) {
	if status >= 500 {
		slog.Error("server error", "status", status, "message", message, "error", err)
	} else {
		slog.Warn("client error", "status", status, "message", message, "error", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(map[string]string{"error": message}); err != nil {
		slog.Error("error response encode failed", "error", err)
	}
}
