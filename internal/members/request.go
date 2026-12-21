// Package members handles requests to join the club's member list.
package members

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// make sure these match front end char limits in html
const (
	maxFullNameLen    = 60
	maxDisplayNameLen = 20
)

// Request is the JSON body of POST /api/members/request.
type Request struct {
	FullName    string `json:"full_name"`
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
}

// PendingMember is one waiting request, as the admin page sees it.
type PendingMember struct {
	ID          int64  `json:"id"`
	FullName    string `json:"full_name"`
	DisplayName string `json:"display_name"`
}

// Routes registers the "add me" endpoint.
func Routes(mux *http.ServeMux, db *pgxpool.Pool, memberPassword string, requireAdmin func(http.Handler) http.Handler) {
	mux.HandleFunc("POST /api/members/request", func(w http.ResponseWriter, r *http.Request) {
		// Refuse bodies bigger than 4 KB; real requests are tiny.
		r.Body = http.MaxBytesReader(w, r.Body, 4<<10)

		var req Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "The request wasn't valid.")
			return
		}

		// TODO: rate limit wrong guesses per IP.
		if !passwordOK(req.Password, memberPassword) {
			writeError(w, http.StatusUnauthorized, "That password isn't right. Ask an officer at practice.")
			return
		}

		req.FullName = strings.TrimSpace(req.FullName)
		req.DisplayName = strings.TrimSpace(req.DisplayName)
		if msg := validate(req); msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}

		const takenMsg = "That display name is already taken. Please choose another."

		taken, err := nameTaken(r.Context(), db, req.DisplayName)
		if err != nil {
			serverError(w, err)
			return
		}
		if taken {
			writeError(w, http.StatusConflict, takenMsg)
			return
		}

		_, err = db.Exec(r.Context(),
			`INSERT INTO pending_member (full_name, display_name) VALUES ($1, $2)`,
			req.FullName, req.DisplayName)
		if err != nil {
			// 23505 is Postgres's "unique violation". It means someone else
			// requested this name between our check and our insert.
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				writeError(w, http.StatusConflict, takenMsg)
				return
			}
			serverError(w, err)
			return
		}

		writeJSON(w, http.StatusCreated, map[string]bool{"ok": true})
	})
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

// passwordOK compares the submitted password to the real one. If no password
// is configured it refuses everyone, so a missing variable can't leave the
// endpoint open.
func passwordOK(given, expected string) bool {
	if expected == "" {
		return false
	}
	// ConstantTimeCompare takes the same time however many characters match,
	// so response timing can't be used to guess the password one letter at a time.
	return subtle.ConstantTimeCompare([]byte(strings.TrimSpace(given)), []byte(expected)) == 1
}

// validate returns a message for the user, or "" if the request is fine.
func validate(req Request) string {
	if req.FullName == "" || req.DisplayName == "" {
		return "Please fill in your full name and a display name."
	}
	// Count characters, not bytes, so names with accents aren't penalized.
	if utf8.RuneCountInString(req.FullName) > maxFullNameLen {
		return fmt.Sprintf("That full name is too long (%d characters max).", maxFullNameLen)
	}
	if utf8.RuneCountInString(req.DisplayName) > maxDisplayNameLen {
		return fmt.Sprintf("That display name is too long (%d characters max).", maxDisplayNameLen)
	}
	return ""
}

// nameTaken reports whether a member or a pending request already uses this
// display name, ignoring upper/lower case.
func nameTaken(ctx context.Context, db *pgxpool.Pool, name string) (bool, error) {
	var taken bool
	err := db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM member WHERE lower(display_name) = lower($1))
		    OR EXISTS (SELECT 1 FROM pending_member WHERE lower(display_name) = lower($1))`,
		name).Scan(&taken)
	return taken, err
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
