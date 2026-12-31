package events

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// These must match the event_code_format constraint in the database.
const (
	codeAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	codeLength   = 5
)

// Info is the public information about one event
type Info struct {
	EventType string          `json:"event_type"`
	Details   json.RawMessage `json:"details"` //tournament, league comp, or pinshoot columns
}

// GenerateCode returns a random event code.
func GenerateCode() (string, error) {
	code := make([]byte, codeLength)
	size := big.NewInt(int64(len(codeAlphabet)))
	for i := range code {
		// A random number from 0 to 35, each equally likely.
		n, err := rand.Int(rand.Reader, size)
		if err != nil {
			return "", fmt.Errorf("generate code: %w", err)
		}
		code[i] = codeAlphabet[n.Int64()]
	}
	return string(code), nil
}

// querier is anything that has the method QueryRow:
// this can be a pool or a transaction (tx).
// this is necessary because findEventID is called with a tx in method save,
// and called with a pool in the check-code endpoint
type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

var ErrWrongEventCode = errors.New("wrong event code")

// findEventID returns the ID of the event that has this code.
func FindEventID(ctx context.Context, q querier, code string) (int64, error) {
	// Codes are stored in uppercase. A NULL code never matches.
	code = strings.ToUpper(strings.TrimSpace(code))
	var eventID int64
	err := q.QueryRow(ctx, `SELECT id FROM event WHERE code = $1`, code).Scan(&eventID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrWrongEventCode
	}
	if err != nil {
		return 0, fmt.Errorf("find event: %w", err)
	}
	return eventID, nil
}

// getInfo looks up an event and its row in the table for its type.
func getInfo(ctx context.Context, q querier, id int64) (Info, error) {
	var info Info
	// Only one of the three joins can match. to_jsonb turns that whole row
	// into JSON; the others are NULL, and COALESCE skips them.
	err := q.QueryRow(ctx, `
		SELECT e.event_type, COALESCE(to_jsonb(t), to_jsonb(l), to_jsonb(p))
		FROM event e
		LEFT JOIN tournament  t ON t.id = e.id
		LEFT JOIN league_comp l ON l.id = e.id
		LEFT JOIN pinshoot    p ON p.id = e.id
		WHERE e.id = $1`, id).Scan(&info.EventType, &info.Details)
	return info, err
}

// Routes registers the events endpoint.
func Routes(mux *http.ServeMux, db *pgxpool.Pool) {

	// Lets the home page check a code before opening the scorecard.
	mux.HandleFunc("POST /api/events/check-code", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			EventCode string `json:"event_code"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		eventID, err := FindEventID(r.Context(), db, req.EventCode)
		if errors.Is(err, ErrWrongEventCode) {
			http.Error(w, "wrong event code", http.StatusUnauthorized)
			return
		}
		if err != nil {
			log.Printf("check event code: %v", err)
			http.Error(w, "could not check event code", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]int64{"event_id": eventID})
	})

	mux.HandleFunc("GET /api/events/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "invalid event ID", http.StatusBadRequest)
			return
		}

		info, err := getInfo(r.Context(), db, id)
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "event not found", http.StatusNotFound)
			return
		}
		if err != nil {
			log.Printf("get event %d: %v", id, err)
			http.Error(w, "could not get event", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "public, max-age=60") // reuse for a minute
		json.NewEncoder(w).Encode(info)
	})
}
