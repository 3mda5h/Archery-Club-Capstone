// Package members handles the club's member list: requests to join, officer's approval/rejection
// of those requests, and the public list of display names.
package members

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Routes registers every members endpoint.
func Routes(mux *http.ServeMux, db *pgxpool.Pool, memberPassword string,
	requireAdmin func(http.Handler) http.Handler) {
	requestRoutes(mux, db, memberPassword)
	publicRoutes(mux, db)
	adminRoutes(mux, db, requireAdmin)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError sends {"error": msg}. The page shows msg to the user.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func serverError(w http.ResponseWriter, err error) {
	log.Printf("members: %v", err) // details stay in the server log
	writeError(w, http.StatusInternalServerError, "Something went wrong on the server. Try again.")
}
