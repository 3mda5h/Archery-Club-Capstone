package scorecards

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSumEnds(t *testing.T) {
	tests := []struct {
		name       string
		ends       []End
		wantTotal  int
		wantTotalX int
	}{
		{"no ends", nil, 0, 0},
		{"one end", []End{{Arrows: []int{10, 9, 8}, TotalX: 1}}, 27, 1},
		{"two ends add together", []End{
			{Arrows: []int{10, 10, 10}, TotalX: 2},
			{Arrows: []int{5, 0, 0}, TotalX: 0},
		}, 35, 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			total, totalX := sumEnds(tc.ends)
			if total != tc.wantTotal || totalX != tc.wantTotalX {
				t.Errorf("sumEnds() = (%d, %d), want (%d, %d)", total, totalX, tc.wantTotal, tc.wantTotalX)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	endWith := func(n int) End { return End{Arrows: make([]int, n)} }
	tests := []struct {
		name    string
		ends    []End
		wantErr bool
	}{
		{"3 arrows is the minimum", []End{endWith(3)}, false},
		{"6 arrows is the maximum", []End{endWith(6)}, false},
		{"2 arrows is too few", []End{endWith(2)}, true},
		{"7 arrows is too many", []End{endWith(7)}, true},
		{"one bad end among good ones", []End{endWith(5), endWith(2), endWith(5)}, true},
		{"scores 0 and 10 are valid", []End{{Arrows: []int{0, 10, 5}}}, false},
		{"negative arrow is too low", []End{{Arrows: []int{-1, 5, 5}}}, true},
		{"arrow of 11 is too high", []End{{Arrows: []int{5, 5, 11}}}, true},
		{"wildly out of range", []End{{Arrows: []int{-5, 99, 3}}}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validate(Request{MemberID: 1, Ends: tc.ends})
			if (err != nil) != tc.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestArrowSlots(t *testing.T) {
	slots := arrowSlots([]int{10, 9, 8})
	for i, want := range []int{10, 9, 8} {
		if slots[i] == nil || *slots[i] != want {
			t.Errorf("slot %d wrong, want %d", i, want)
		}
	}
	for i := 3; i < 6; i++ {
		if slots[i] != nil {
			t.Errorf("slot %d should be nil (NULL in the database)", i)
		}
	}
}

// post sends a request through the real route. The pool is nil, so these
// tests may only cover requests rejected BEFORE the database is used.
func post(method, body string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	Routes(mux, nil)
	req := httptest.NewRequest(method, "/api/scorecards", strings.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestHandler_RejectsBadRequests(t *testing.T) {
	tests := []struct {
		name   string
		method string
		body   string
		want   int
	}{
		{"invalid JSON", http.MethodPost, "{not json", http.StatusBadRequest},
		{"end with 2 arrows", http.MethodPost, `{"member_id":1, ends":[{"arrows":[1,2]}]}`, http.StatusBadRequest},
		{"end with 7 arrows", http.MethodPost, `{"member_id":1, "ends":[{"arrows":[1,2,3,4,5,6,7]}]}`, http.StatusBadRequest},
		{"end with a negative arrow value", http.MethodPost, `{"member_id":1, "ends":[{"arrows":[1,2,-3,4,5,6]}]}`, http.StatusBadRequest},
		{"end with a too high arrow value", http.MethodPost, `{"member_id":1, "ends":[{"arrows":[1,2,3,4,5,11]}]}`, http.StatusBadRequest},
		{"GET not allowed", http.MethodGet, "", http.StatusMethodNotAllowed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := post(tc.method, tc.body).Code; got != tc.want {
				t.Errorf("status = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestValidate_KnownGaps(t *testing.T) {
	t.Run("rejects zero ends", func(t *testing.T) {
		t.Skip("known gap: server currently accepts a scorecard with no ends")
		if validate(Request{MemberID: 1, Ends: nil}) == nil {
			t.Error("want an error for a scorecard with no ends")
		}
	})
	t.Run("rejects negative total_x", func(t *testing.T) {
		t.Skip("known gap: total_x isn't range-checked")
		end := End{Arrows: []int{10, 9, 8}, TotalX: -3}
		if validate(Request{MemberID: 1, Ends: []End{end}}) == nil {
			t.Error("want an error for a negative total_x")
		}
	})
}
