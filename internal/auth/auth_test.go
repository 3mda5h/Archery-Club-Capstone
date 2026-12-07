package auth

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func TestNew_PanicsWithoutStore(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("New with nil Store should panic")
		}
	}()
	New(Config{})
}

func TestNew_AppliesDefaults(t *testing.T) {
	s := New(Config{Store: NewMemoryStore()})
	if s.cfg.AdminLoginTTL != 8*time.Hour {
		t.Errorf("AdminLoginTTL: got %v, want 8h", s.cfg.AdminLoginTTL)
	}
	if s.cfg.IPFailures != 5 {
		t.Errorf("IPFailures: got %d, want 5", s.cfg.IPFailures)
	}
	if s.cfg.IPWindow != 15*time.Minute {
		t.Errorf("IPWindow: got %v, want 15m", s.cfg.IPWindow)
	}
	if s.cfg.Now == nil {
		t.Error("Now should default to time.Now")
	}
	if s.adminIP == nil {
		t.Error("adminIP limiter not created")
	}
}

func TestNew_KeepsExplicitValues(t *testing.T) {
	clock := newFakeClock()
	s := New(Config{
		Store:         NewMemoryStore(),
		AdminLoginTTL: time.Hour,
		IPFailures:    3,
		IPWindow:      time.Minute,
		Now:           clock.Now,
	})
	if s.cfg.AdminLoginTTL != time.Hour || s.cfg.IPFailures != 3 || s.cfg.IPWindow != time.Minute {
		t.Errorf("explicit values overwritten: %+v", s.cfg)
	}
	if !s.cfg.Now().Equal(clock.Now()) {
		t.Error("custom Now not kept")
	}
}

func TestHashPassword(t *testing.T) {
	h1, err := HashPassword(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(h1), testPassword) {
		t.Error("hash contains the plain-text password")
	}
	if err := bcrypt.CompareHashAndPassword(h1, []byte(testPassword)); err != nil {
		t.Errorf("hash doesn't verify against the password: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword(h1, []byte("wrong")); err == nil {
		t.Error("hash verifies against the wrong password")
	}
	h2, _ := HashPassword(testPassword)
	if string(h1) == string(h2) {
		t.Error("two hashes of the same password are identical; expected a random salt")
	}
}

func TestNewToken(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		tok, err := newToken()
		if err != nil {
			t.Fatal(err)
		}
		raw, err := base64.RawURLEncoding.DecodeString(tok)
		if err != nil {
			t.Fatalf("token %q isn't raw URL-safe base64: %v", tok, err)
		}
		if len(raw) != 32 {
			t.Fatalf("token has %d bytes, want 32", len(raw))
		}
		if seen[tok] {
			t.Fatal("duplicate token")
		}
		seen[tok] = true
	}
}

func TestHashToken(t *testing.T) {
	sum := sha256.Sum256([]byte("abc"))
	want := hex.EncodeToString(sum[:])
	if got := hashToken("abc"); got != want {
		t.Errorf("hashToken(abc) = %s, want %s", got, want)
	}
	if hashToken("abc") != hashToken("abc") {
		t.Error("hashToken isn't deterministic")
	}
	if hashToken("abc") == hashToken("abd") {
		t.Error("different tokens hash the same")
	}
	if len(hashToken("x")) != 64 {
		t.Error("hash should be 64 hex chars")
	}
}

func TestReadJSON(t *testing.T) {
	type payload struct {
		Password string `json:"password"`
	}
	tests := []struct {
		name     string
		body     string
		wantOK   bool
		wantPass string
	}{
		{"valid", `{"password":"pw"}`, true, "pw"},
		{"empty body leaves value", ``, true, "preset"},
		{"invalid JSON", `{"password":`, false, ""},
		{"wrong type", `{"password":123}`, false, ""},
		{"unknown field", `{"password":"pw","admin":true}`, false, ""},
		{"too large", `{"password":"` + strings.Repeat("a", 5000) + `"}`, false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			v := payload{Password: "preset"}
			ok := readJSON(rec, req, &v)
			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}
			if !ok {
				assertError(t, rec, http.StatusBadRequest)
				return
			}
			if v.Password != tt.wantPass {
				t.Errorf("password = %q, want %q", v.Password, tt.wantPass)
			}
			if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
				t.Error("readJSON wrote a response on success")
			}
		})
	}
}

func TestWriteError(t *testing.T) {
	rec := httptest.NewRecorder()
	writeError(rec, http.StatusTeapot, "Short and stout.")
	if msg := assertError(t, rec, http.StatusTeapot); msg != "Short and stout." {
		t.Errorf("message = %q", msg)
	}
}

func TestServerError_HidesDetails(t *testing.T) {
	rec := httptest.NewRecorder()
	serverError(rec, errors.New("pq: password authentication failed for user postgres"))
	msg := assertError(t, rec, http.StatusInternalServerError)
	if strings.Contains(msg, "postgres") {
		t.Errorf("internal error leaked to the client: %q", msg)
	}
}

func TestTooMany_RetryAfter(t *testing.T) {
	tests := []struct {
		retry time.Duration
		want  string
	}{
		{0, "1"},
		{-time.Second, "1"},
		{200 * time.Millisecond, "1"},
		{1200 * time.Millisecond, "2"}, // rounds up, never tells clients to retry early
		{3 * time.Minute, "180"},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		tooMany(rec, tt.retry, "Slow down.")
		assertError(t, rec, http.StatusTooManyRequests)
		if got := rec.Header().Get("Retry-After"); got != tt.want {
			t.Errorf("retry %v: Retry-After = %q, want %q", tt.retry, got, tt.want)
		}
	}
}

func TestMemoryStore_AdminTokens(t *testing.T) {
	ctx := context.Background()
	m := NewMemoryStore()
	exp := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	if _, err := m.GetAdminToken(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("get missing: err = %v, want ErrNotFound", err)
	}
	if err := m.SaveAdminToken(ctx, AdminToken{Hash: "h1", ExpiresAt: exp}); err != nil {
		t.Fatal(err)
	}
	got, err := m.GetAdminToken(ctx, "h1")
	if err != nil || got.Hash != "h1" || !got.ExpiresAt.Equal(exp) {
		t.Fatalf("get h1 = %+v, %v", got, err)
	}
	// Saving the same hash again overwrites it.
	later := exp.Add(time.Hour)
	_ = m.SaveAdminToken(ctx, AdminToken{Hash: "h1", ExpiresAt: later})
	if got, _ := m.GetAdminToken(ctx, "h1"); !got.ExpiresAt.Equal(later) {
		t.Error("save didn't overwrite existing token")
	}
	if err := m.DeleteAdminToken(ctx, "h1"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.GetAdminToken(ctx, "h1"); !errors.Is(err, ErrNotFound) {
		t.Error("token still there after delete")
	}
	if err := m.DeleteAdminToken(ctx, "never-existed"); err != nil {
		t.Errorf("deleting a missing token should be a no-op, got %v", err)
	}
}

// MemoryStore must satisfy Store; this fails to compile otherwise.
var _ Store = (*MemoryStore)(nil)
