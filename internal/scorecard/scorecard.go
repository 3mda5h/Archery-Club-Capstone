// Package scorecard saves submitted scorecards to the database.
package scorecard

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Test values until events, members, and bows come from the request.
// They match the test event (id 1) and test member already in Supabase.
const (
	testEventID    = 1
	testDistanceYd = 20
	testTargetCm   = 40
	testUsername   = "emily"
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
	Ends      []End  `json:"ends"`
}

// Routes registers the scorecard endpoint.
func Routes(mux *http.ServeMux, db *pgxpool.Pool) {
	mux.HandleFunc("POST /api/scorecards", func(w http.ResponseWriter, r *http.Request) {
		var req Request

		// Parse the JSON body.
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		// The end table has columns for 3 to 6 arrows.
		for i, e := range req.Ends {
			if len(e.Arrows) < 3 || len(e.Arrows) > 6 {
				http.Error(w, fmt.Sprintf("end %d must have 3 to 6 arrows", i+1), http.StatusBadRequest)
				return
			}
		}

		id, total, err := save(r.Context(), db, req)
		if err != nil {
			log.Printf("scorecard: %v", err) // details stay in the server log
			http.Error(w, "could not save scorecard", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)

		// Reply with the new id and score.
		json.NewEncoder(w).Encode(map[string]int64{"id": id, "final_score": int64(total)})
	})
}

// save adds up the score and inserts the scorecard and its ends in one
// transaction, so a failure part way through saves nothing.
func save(ctx context.Context, db *pgxpool.Pool, req Request) (int64, int, error) {
	total, totalX := 0, 0
	for _, e := range req.Ends {
		for _, a := range e.Arrows {
			total += a
		}
		totalX += e.TotalX
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback(ctx) // does nothing after a successful Commit

	var memberID int64
	err = tx.QueryRow(ctx, `SELECT id FROM member WHERE user_name = $1`, testUsername).Scan(&memberID)
	if err != nil {
		return 0, 0, fmt.Errorf("find member %q: %w", testUsername, err)
	}

	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO scorecard (event_fk, member_fk, submitted_at, distance_yd,
		                       target_size_cm, bow, final_score, total_x)
		VALUES ($1, $2, now(), $3, $4, $5, $6, $7)
		RETURNING id`,
		testEventID, memberID, testDistanceYd, testTargetCm, testBow, total, totalX,
	).Scan(&id)
	if err != nil {
		return 0, 0, fmt.Errorf("insert scorecard: %w", err)
	}

	// "end" is a reserved word in SQL, so it must be quoted.
	for i, e := range req.Ends {
		// Spread the arrows into the 6 arrow columns; unused ones stay NULL.
		var slots [6]*int
		for j := range e.Arrows {
			slots[j] = &e.Arrows[j]
		}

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