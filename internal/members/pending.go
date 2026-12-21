// Package members handles requests to join the club's member list.
package members

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PendingMember is one waiting request, as the admin page sees it.
type PendingMember struct {
	ID          int64  `json:"id"`
	FullName    string `json:"full_name"`
	DisplayName string `json:"display_name"`
}

// adminRoutes registers the officer-only endpoints for pending requests.
func adminRoutes(mux *http.ServeMux, db *pgxpool.Pool, requireAdmin func(http.Handler) http.Handler) {
	mux.Handle("GET /api/admin/pending", requireAdmin(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			rows, err := db.Query(r.Context(),
				`SELECT id, full_name, display_name FROM pending_member ORDER BY requested_at`)
			if err != nil {
				serverError(w, err)
				return
			}
			defer rows.Close()

			pending := []PendingMember{} // empty slice, so JSON is [] and not null
			for rows.Next() {
				var p PendingMember
				if err := rows.Scan(&p.ID, &p.FullName, &p.DisplayName); err != nil {
					serverError(w, err)
					return
				}
				pending = append(pending, p)
			}
			if err := rows.Err(); err != nil {
				serverError(w, err)
				return
			}

			w.Header().Set("Cache-Control", "no-store") // keep admin data out of caches
			writeJSON(w, http.StatusOK, pending)
		})))
}
