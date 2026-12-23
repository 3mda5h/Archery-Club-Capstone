package members

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"
)

// These tests need no database. Every request they send is rejected BEFORE
// the handler would touch the database, so the pool is nil. If a test here
// ever reaches the database by mistake, it panics instead of passing quietly.

const testMemberPassword = "club-secret"

// allowAll stands in for auth.RequireAdmin when the officer check isn't the
// thing under test. denyAll stands in for a logged-out visitor.
func allowAll(next http.Handler) http.Handler { return next }

func denyAll(http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusUnauthorized, "Log in as an officer first.")
	})
}

// call sends a request through the real routes and returns the response.
func call(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func newMux(memberPassword string, requireAdmin func(http.Handler) http.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	Routes(mux, nil, memberPassword, requireAdmin)
	return mux
}

// requestBody builds the JSON the add-me form sends.
func requestBody(fullName, displayName, password string) string {
	b, _ := json.Marshal(Request{FullName: fullName, DisplayName: displayName, Password: password})
	return string(b)
}

func errorMessage(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response isn't {\"error\": ...} JSON: %q", rec.Body.String())
	}
	return body.Error
}

func TestCapitalizeName(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"lowercase", "emily smith", "Emily Smith"},
		{"already correct", "Emily Smith", "Emily Smith"},
		{"hyphenated", "mary-jane watson", "Mary-Jane Watson"},
		{"inner capitals are kept", "DeShawn McDonald", "DeShawn McDonald"},
		{"accented first letter", "élodie durand", "Élodie Durand"},
		{"all caps is left alone", "JOHN SMITH", "JOHN SMITH"},
		{"three words", "ana maria lopez", "Ana Maria Lopez"},
		{"empty", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := capitalizeName(tc.in); got != tc.want {
				t.Errorf("capitalizeName(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestPasswordOK(t *testing.T) {
	tests := []struct {
		name            string
		given, expected string
		want            bool
	}{
		{"correct", "club-secret", "club-secret", true},
		{"wrong", "club-secrett", "club-secret", false},
		{"case matters", "Club-Secret", "club-secret", false},
		{"phone keyboards add trailing spaces", "club-secret  ", "club-secret", true},
		{"empty guess", "", "club-secret", false},
		{"nothing configured refuses everyone", "anything", "", false},
		{"nothing configured refuses an empty guess too", "", "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := passwordOK(tc.given, tc.expected); got != tc.want {
				t.Errorf("passwordOK(%q, %q) = %v, want %v", tc.given, tc.expected, got, tc.want)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	// Two words that together are exactly n characters long.
	fullNameOfLen := func(n int) string { return strings.Repeat("a", n-2) + " b" }

	tests := []struct {
		name    string
		req     Request
		wantMsg string // "" means the request is fine
	}{
		{"typical request", Request{FullName: "Emily Smith", DisplayName: "quiverfull"}, ""},
		{"empty full name", Request{FullName: "", DisplayName: "quiverfull"}, "fill in"},
		{"empty display name", Request{FullName: "Emily Smith", DisplayName: ""}, "fill in"},
		{"one-word full name", Request{FullName: "Emily", DisplayName: "quiverfull"}, "first and last name"},
		{"full name at the limit", Request{FullName: fullNameOfLen(maxFullNameLen), DisplayName: "x"}, ""},
		{"full name over the limit", Request{FullName: fullNameOfLen(maxFullNameLen + 1), DisplayName: "x"}, "full name is too long"},
		{"display name at the limit", Request{FullName: "Emily Smith", DisplayName: strings.Repeat("d", maxDisplayNameLen)}, ""},
		{"display name over the limit", Request{FullName: "Emily Smith", DisplayName: strings.Repeat("d", maxDisplayNameLen+1)}, "display name is too long"},
		// Limits count characters, not bytes, so accents aren't penalized.
		{"accented display name at the limit", Request{FullName: "Emily Smith", DisplayName: strings.Repeat("é", maxDisplayNameLen)}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := validate(tc.req)
			if tc.wantMsg == "" {
				if got != "" {
					t.Errorf("validate() = %q, want no error", got)
				}
				return
			}
			if !strings.Contains(got, tc.wantMsg) {
				t.Errorf("validate() = %q, want a message containing %q", got, tc.wantMsg)
			}
		})
	}

	// Guards the test data itself: the "accented" case only proves something
	// if the string really is longer in bytes than in characters.
	s := strings.Repeat("é", maxDisplayNameLen)
	if len(s) <= utf8.RuneCountInString(s) {
		t.Fatal("test data should have more bytes than characters")
	}
}

func TestAddMe_RejectedBeforeTheDatabase(t *testing.T) {
	tests := []struct {
		name       string
		configured string // the server's MEMBER_PASSWORD
		body       string
		wantStatus int
		wantMsg    string
	}{
		{"invalid JSON", testMemberPassword, "{not json", http.StatusBadRequest, "wasn't valid"},
		{"body over 4 KB", testMemberPassword, `{"full_name":"` + strings.Repeat("a", 5<<10) + `"}`, http.StatusBadRequest, "wasn't valid"},
		{"wrong password", testMemberPassword, requestBody("Emily Smith", "quiverfull", "nope"), http.StatusUnauthorized, "password isn't right"},
		{"no password sent", testMemberPassword, requestBody("Emily Smith", "quiverfull", ""), http.StatusUnauthorized, "password isn't right"},
		{"server has no password configured", "", requestBody("Emily Smith", "quiverfull", ""), http.StatusUnauthorized, "password isn't right"},
		{"one-word full name", testMemberPassword, requestBody("Emily", "quiverfull", testMemberPassword), http.StatusBadRequest, "first and last name"},
		{"whitespace-only full name", testMemberPassword, requestBody("   ", "quiverfull", testMemberPassword), http.StatusBadRequest, "fill in"},
		{"empty display name", testMemberPassword, requestBody("Emily Smith", "  ", testMemberPassword), http.StatusBadRequest, "fill in"},
		{"full name too long", testMemberPassword, requestBody(strings.Repeat("a", maxFullNameLen)+" b", "quiverfull", testMemberPassword), http.StatusBadRequest, "too long"},
		{"display name too long", testMemberPassword, requestBody("Emily Smith", strings.Repeat("d", maxDisplayNameLen+1), testMemberPassword), http.StatusBadRequest, "too long"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := call(newMux(tc.configured, allowAll), http.MethodPost, "/api/members/request", tc.body)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
			if msg := errorMessage(t, rec); !strings.Contains(msg, tc.wantMsg) {
				t.Errorf("error = %q, want it to contain %q", msg, tc.wantMsg)
			}
		})
	}
}

// Someone without the password shouldn't learn anything about what the
// server will or won't accept, so the password is checked first.
func TestAddMe_PasswordCheckedBeforeValidation(t *testing.T) {
	body := requestBody("", "", "wrong")
	rec := call(newMux(testMemberPassword, allowAll), http.MethodPost, "/api/members/request", body)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestAdminRoutes_RequireAdmin(t *testing.T) {
	mux := newMux(testMemberPassword, denyAll)
	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, "/api/admin/pending"},
		{http.MethodPost, "/api/admin/pending/1/approve"},
		{http.MethodPost, "/api/admin/pending/1/reject"},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			if got := call(mux, tc.method, tc.path, "").Code; got != http.StatusUnauthorized {
				t.Errorf("status = %d, want %d for a logged-out visitor", got, http.StatusUnauthorized)
			}
		})
	}
}

func TestAdminRoutes_RejectBadIDs(t *testing.T) {
	mux := newMux(testMemberPassword, allowAll)
	for _, id := range []string{"abc", "1.5", "99999999999999999999", "-"} {
		for _, action := range []string{"approve", "reject"} {
			t.Run(action+" "+id, func(t *testing.T) {
				rec := call(mux, http.MethodPost, "/api/admin/pending/"+id+"/"+action, "")
				if rec.Code != http.StatusBadRequest {
					t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
				}
			})
		}
	}
}

func TestRoutes_WrongMethodsAreRefused(t *testing.T) {
	mux := newMux(testMemberPassword, allowAll)
	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, "/api/members/request"},
		{http.MethodPost, "/api/members"},
		{http.MethodGet, "/api/admin/pending/1/approve"},
		{http.MethodGet, "/api/admin/pending/1/reject"},
		{http.MethodPost, "/api/admin/pending"},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			if got := call(mux, tc.method, tc.path, "").Code; got != http.StatusMethodNotAllowed {
				t.Errorf("status = %d, want %d", got, http.StatusMethodNotAllowed)
			}
		})
	}
}
