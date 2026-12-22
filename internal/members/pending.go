// Package members handles requests to join the club's member list.
package members

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PendingMember is one waiting request, as the admin page sees it.
type PendingMember struct {
	ID          int64  `json:"id"`
	FullName    string `json:"full_name"`
	DisplayName string `json:"display_name"`
}

// pendingID reads {id} from the URL. On a bad value it replies with an
// error and returns false, so the caller just returns.
func pendingID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "That request id isn't valid.")
		return 0, false
	}
	return id, true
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
	mux.Handle("POST /api/admin/pending/{id}/approve", requireAdmin(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			id, ok := pendingID(w, r)
			if !ok {
				return
			}

			// One statement: delete the pending row and insert what it
			// returned into member. Postgres runs a single statement as a
			// unit, so if the insert fails, the delete is undone too.
			tag, err := db.Exec(r.Context(), `
				WITH moved AS (
					DELETE FROM pending_member WHERE id = $1
					RETURNING full_name, display_name
				)
				INSERT INTO member (full_name, display_name, date_joined)
				SELECT full_name, display_name, CURRENT_DATE FROM moved`, id)
			if err != nil {
				var pgErr *pgconn.PgError
				if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique violation
					writeError(w, http.StatusConflict,
						"A member already has that display name. Reject this request and ask them to sign up again with a different one.")
					return
				}
				serverError(w, err)
				return
			}
			if tag.RowsAffected() == 0 {
				writeError(w, http.StatusNotFound, "That request is no longer pending.")
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})))

	mux.Handle("POST /api/admin/pending/{id}/reject", requireAdmin(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			id, ok := pendingID(w, r)
			if !ok {
				return
			}
			tag, err := db.Exec(r.Context(), `DELETE FROM pending_member WHERE id = $1`, id)
			if err != nil {
				serverError(w, err)
				return
			}
			if tag.RowsAffected() == 0 {
				writeError(w, http.StatusNotFound, "That request is no longer pending.")
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})))
}
