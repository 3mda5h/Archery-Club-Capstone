package auth

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Shared test helpers for the auth package.

// TestMain silences the package's log output so test runs stay readable.
// Run with -v and AUTH_TEST_LOG=1 to see it.
func TestMain(m *testing.M) {
	if os.Getenv("AUTH_TEST_LOG") == "" {
		log.SetOutput(io.Discard)
	}
	os.Exit(m.Run())
}

const testPassword = "correct horse battery staple"

// fakeClock is a controllable clock for Config.Now.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{t: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// failingStore wraps MemoryStore and can be told to fail individual calls.
type failingStore struct {
	*MemoryStore
	failSave, failGet, failDelete bool
}

var errStoreDown = errors.New("store is down")

func (f *failingStore) SaveAdminToken(ctx context.Context, t AdminToken) error {
	if f.failSave {
		return errStoreDown
	}
	return f.MemoryStore.SaveAdminToken(ctx, t)
}

func (f *failingStore) GetAdminToken(ctx context.Context, hash string) (AdminToken, error) {
	if f.failGet {
		return AdminToken{}, errStoreDown
	}
	return f.MemoryStore.GetAdminToken(ctx, hash)
}

func (f *failingStore) DeleteAdminToken(ctx context.Context, hash string) error {
	if f.failDelete {
		return errStoreDown
	}
	return f.MemoryStore.DeleteAdminToken(ctx, hash)
}

// testEnv bundles a Service with its mux, clock and store.
type testEnv struct {
	t     *testing.T
	svc   *Service
	mux   *http.ServeMux
	clock *fakeClock
	store *failingStore
}

// newTestEnv builds a Service with the admin password set to testPassword.
// Use bcrypt.MinCost so tests stay fast; HashPassword is tested separately.
func newTestEnv(t *testing.T, mutate ...func(*Config)) *testEnv {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	clock := newFakeClock()
	store := &failingStore{MemoryStore: NewMemoryStore()}
	cfg := Config{
		Store:             store,
		AdminPasswordHash: hash,
		Now:               clock.Now,
	}
	for _, m := range mutate {
		m(&cfg)
	}
	svc := New(cfg)
	mux := http.NewServeMux()
	svc.Routes(mux)
	return &testEnv{t: t, svc: svc, mux: mux, clock: clock, store: store}
}

type reqOpt func(*http.Request)

func withCookie(value string) reqOpt {
	return func(r *http.Request) { r.AddCookie(&http.Cookie{Name: adminCookie, Value: value}) }
}

func withRemoteAddr(addr string) reqOpt {
	return func(r *http.Request) { r.RemoteAddr = addr }
}

func withHeader(k, v string) reqOpt {
	return func(r *http.Request) { r.Header.Set(k, v) }
}

func (e *testEnv) do(method, path, body string, opts ...reqOpt) *httptest.ResponseRecorder {
	e.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, o := range opts {
		o(req)
	}
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, req)
	return rec
}

func (e *testEnv) login(password string, opts ...reqOpt) *httptest.ResponseRecorder {
	e.t.Helper()
	body, _ := json.Marshal(map[string]string{"password": password})
	return e.do(http.MethodPost, "/api/admin/login", string(body), opts...)
}

// mustLogin logs in with the right password and returns the cookie value.
func (e *testEnv) mustLogin(opts ...reqOpt) string {
	e.t.Helper()
	rec := e.login(testPassword, opts...)
	if rec.Code != http.StatusNoContent {
		e.t.Fatalf("login: got %d, want 204; body %s", rec.Code, rec.Body)
	}
	c := findCookie(rec, adminCookie)
	if c == nil || c.Value == "" {
		e.t.Fatal("login: no admin cookie set")
	}
	return c.Value
}

func findCookie(rec *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// assertError checks status, JSON content type, no-store and a non-empty
// {"error": ...} message, and returns the message.
func assertError(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int) string {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status: got %d, want %d; body %s", rec.Code, wantStatus, rec.Body)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type: got %q, want application/json", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control: got %q, want no-store", cc)
	}
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("error body isn't JSON: %v (%s)", err, rec.Body)
	}
	if body.Error == "" {
		t.Error("error message is empty")
	}
	return body.Error
}
