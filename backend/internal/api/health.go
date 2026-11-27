package api

import (
	"context"
	"log"
	"net/http"
	"time"
)

// health reports whether the app and its database are working.
// 200 when everything is fine, 503 when the database is unreachable.
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := s.pingDB(ctx); err != nil {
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

// pingDB reaches through GORM to the underlying *sql.DB to check the connection.
func (s *Server) pingDB(ctx context.Context) error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}