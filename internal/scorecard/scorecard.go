// Package scorecard saves submitted scorecards to the database.
package scorecard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Test values until events, members, and bows come from the request.
// They match the test event (id 1) and test member already in Supabase.
const (
	testDistanceYd = 20
	testTargetCm   = 40
	testBow        = "recurve"
)

// End is one end: its arrow scores in order and how many were X's.
type End struct {
	Arrows []int `json:"arrows"`
	TotalX int   `json:"total_x"`
}

// Request is the JSON body of POST /api/scorecards.
type Request struct {
	EventCode string `json:"event_code"` // not checked yet
	MemberID  int64  `json:"member_id"`
	Ends      []End  `json:"ends"`
}

var errUnknownMember = errors.New("unknown member")
var errWrongEventCode = errors.New("wrong event code")

// Routes registers the scorecard endpoint.
func Routes(mux *http.ServeMux, db *pgxpool.Pool) {
	mux.HandleFunc("POST /api/scorecards", func(w http.ResponseWriter, r *http.Request) {
		var req Request

		// Parse the JSON body.
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		if err := validate(req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		id, total, err := save(r.Context(), db, req)
		if err != nil {
			log.Printf("scorecard: %v", err) // details stay in the server log
			if errors.Is(err, errUnknownMember) {
				http.Error(w, "invalid request: member ID does not exist", http.StatusBadRequest)
				return
			}
			if errors.Is(err, errWrongEventCode) {
				http.Error(w, "wrong event code", http.StatusUnauthorized)
				return
			}
			http.Error(w, "could not save scorecard", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)

		// Reply with the new id and score.
		json.NewEncoder(w).Encode(map[string]int64{"id": id, "final_score": int64(total)})
	})
	// Lets the home page check a code before opening the scorecard.
	mux.HandleFunc("POST /api/event-code/check", func(w http.ResponseWriter, r *http.Request) {
		var req Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		_, err := findEventID(r.Context(), db, req.EventCode)
		if errors.Is(err, errWrongEventCode) {
			http.Error(w, "wrong event code", http.StatusUnauthorized)
			return
		}
		if err != nil {
			log.Printf("check event code: %v", err)
			http.Error(w, "could not check event code", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

// sumEnds adds up every arrow and every per-end X count.
func sumEnds(ends []End) (total, totalX int) {
	for _, e := range ends {
		for _, a := range e.Arrows {
			total += a
		}
		totalX += e.TotalX
	}
	return total, totalX
}

// validate checks the request before anything touches the database.
func validate(req Request) error {
	if req.MemberID <= 0 {
		return errors.New("member_id is required")
	}
	for i, e := range req.Ends {
		if len(e.Arrows) < 3 || len(e.Arrows) > 6 {
			return fmt.Errorf("end %d must have 3 to 6 arrows", i+1)
		}
		for j, a := range e.Arrows {
			if a > 10 || a < 0 {
				return fmt.Errorf("arrow %d in end %d is not a valid score", j+1, i+1)
			}
		}
	}
	return nil
}

// arrowSlots spreads arrows into the 6 arrow columns; unused ones stay nil (NULL).
// this is needed because the request will have exactly the number of submitted arrows, without the NULL entries if it is less than 6 per end
// Callers must check there are at most 6 arrows first (validate does).
func arrowSlots(arrows []int) [6]*int {
	var slots [6]*int
	for j := range arrows {
		slots[j] = &arrows[j]
	}
	return slots
}

// querier is anything that has the method QueryRow:
// this can be a pool or a transaction (tx).
// this is necessary because findEventID is called with a tx in method save,
// and called with a pool in the check-code endpoint
type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// findEventID returns the ID of the event that has this code.
func findEventID(ctx context.Context, q querier, code string) (int64, error) {
	// Codes are stored in uppercase. A NULL code never matches.
	code = strings.ToUpper(strings.TrimSpace(code))
	var eventID int64
	err := q.QueryRow(ctx, `SELECT id FROM event WHERE code = $1`, code).Scan(&eventID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, errWrongEventCode
	}
	if err != nil {
		return 0, fmt.Errorf("find event: %w", err)
	}
	return eventID, nil
}

// save adds up the score and inserts the scorecard and its ends in one
// transaction, so a failure part way through saves nothing.
func save(ctx context.Context, db *pgxpool.Pool, req Request) (int64, int, error) {
	total, totalX := sumEnds(req.Ends)

	tx, err := db.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	// defer runs after all return statements
	// rollback ensures a incomplete transaction (tx) is closed and discarded in the case of an error
	// rollback does nothing after a successful Commit
	defer tx.Rollback(ctx)

	// Find the event this code belongs to. Codes are stored in uppercase.
	eventID, err := findEventID(ctx, tx, req.EventCode)
	if err != nil {
		return 0, 0, err
	}

	var memberExists bool
	err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM member WHERE id = $1)`, req.MemberID).Scan(&memberExists)
	if err != nil {
		return 0, 0, fmt.Errorf("member %d: %w does not exist", req.MemberID, err)
	}
	if !memberExists {
		return 0, 0, errUnknownMember
	}

	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO scorecard (event_fk, member_fk, submitted_at, distance_yd,
		                       target_size_cm, bow, final_score, total_x)
		VALUES ($1, $2, now(), $3, $4, $5, $6, $7)
		RETURNING id`,
		eventID, req.MemberID, testDistanceYd, testTargetCm, testBow, total, totalX,
	).Scan(&id)
	if err != nil {
		return 0, 0, fmt.Errorf("insert scorecard: %w", err)
	}

	// "end" is a reserved word in SQL, so it must be quoted.
	for i, e := range req.Ends {
		// Spread the arrows into the 6 arrow columns; unused ones stay NULL.
		slots := arrowSlots(e.Arrows)

		_, err = tx.Exec(ctx, `
			INSERT INTO "end" (scorecard_fk, end_number, arrow_1, arrow_2, arrow_3,
			                   arrow_4, arrow_5, arrow_6, total_x)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			id, i+1, slots[0], slots[1], slots[2], slots[3], slots[4], slots[5], e.TotalX)
		if err != nil {
			return 0, 0, fmt.Errorf("insert end %d: %w", i+1, err)
		}
	}

	return id, total, tx.Commit(ctx)
}
