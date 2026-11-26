package api

import (
	"context"
	"log"
	"net/http"
	"time"
)

// health reports whether the app and its database are working.
// It returns 200 when everything is fine and 503 when the database is unreachable.
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	// Derive from the request context: it is cancelled if the client disconnects.
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := s.db.Ping(ctx); err != nil {
		// Log the real reason on the server, but don't leak details to the client.
		log.Printf("health: database ping failed: %v", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status":   "degraded",
			"database": "down",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status":   "ok",
		"database": "up",
	})
}