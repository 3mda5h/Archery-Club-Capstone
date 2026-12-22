package members

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PublicMember is what the "Your name" dropdown needs. It deliberately has
// no full_name field, so the real names can't leak out of this endpoint.
type PublicMember struct {
	ID          int64  `json:"id"`
	DisplayName string `json:"display_name"`
}

// publicRoutes registers the endpoints anyone can call without logging in.
func publicRoutes(mux *http.ServeMux, db *pgxpool.Pool) {
	mux.HandleFunc("GET /api/members", func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(r.Context(),
			`SELECT id, display_name FROM member ORDER BY lower(display_name)`)
		if err != nil {
			serverError(w, err)
			return
		}
		defer rows.Close()

		members := []PublicMember{} // empty slice, so JSON is [] and not null
		for rows.Next() {
			var m PublicMember
			if err := rows.Scan(&m.ID, &m.DisplayName); err != nil {
				serverError(w, err)
				return
			}
			members = append(members, m)
		}
		if err := rows.Err(); err != nil {
			serverError(w, err)
			return
		}

		// Let browsers reuse the list for a minute: it changes rarely, and
		// repeat visits on a weak connection can skip the request.
		w.Header().Set("Cache-Control", "public, max-age=60")
		writeJSON(w, http.StatusOK, members)
	})
}
