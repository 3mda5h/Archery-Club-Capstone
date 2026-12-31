package main

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"github.com/3mda5h/Archery-Club-Capstone/internal/auth"
	"github.com/3mda5h/Archery-Club-Capstone/internal/db"
	"github.com/3mda5h/Archery-Club-Capstone/internal/events"
	"github.com/3mda5h/Archery-Club-Capstone/internal/members"
	"github.com/3mda5h/Archery-Club-Capstone/internal/scorecards"
)

func main() {
	// Load variables from .env
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("could not read .env: %v", err)
	}

	// Connect to the database. Stop right away if it fails, so a bad
	// DATABASE_URL shows up at startup instead of when someone submits.
	// Give up after 10 seconds so startup can't hang forever.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := db.Open(ctx, os.Getenv("DATABASE_URL"))
	cancel()
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()
	log.Println("connected to database")

	//"multiplexer" - go's router that checks the request URL and decides which handler should respond
	mux := http.NewServeMux()

	port := os.Getenv("PORT") //read the port env variable that Vercel sets
	onVercel := port != ""
	if !onVercel { //if running locally, this env variable wont exist
		port = "4000"                                          //port used for local development
		mux.Handle("/", http.FileServer(http.Dir("./public"))) //serve public folder on local machine
	}

	authService := auth.New(auth.Config{
		Store:             auth.NewPostgresStore(pool),
		AdminPasswordHash: adminPasswordHash(),
		TrustProxyHeaders: onVercel,
		SecureCookies:     onVercel,
	})
	authService.Routes(mux)

	memberPassword := strings.TrimSpace(os.Getenv("MEMBER_PASSWORD"))
	if memberPassword == "" {
		log.Println("MEMBER_PASSWORD is not set, so adding members is disabled")
	}

	members.Routes(mux, pool, memberPassword, authService.RequireAdmin)
	scorecards.Routes(mux, pool)
	events.Routes(mux, pool)

	srv := &http.Server{
		Addr: ":" + port,
		// Rejects cross-site form posts and fetches (CSRF) on POST endpoints.
		Handler:           http.NewCrossOriginProtection().Handler(mux),
		ReadHeaderTimeout: 10 * time.Second, // don't let slow clients hold connections open
	}
	if !onVercel {
		log.Printf("listening on http://localhost:%s", port)
	}
	log.Fatal(srv.ListenAndServe()) //listenAndServe only returns if theres an error, which will be printed by Log.Fatal
}

// adminPasswordHash reads ADMIN_PASSWORD and hashes it right away so the
// plain text isn't kept around. It returns nil, disabling admin login, if
// the variable isn't set.
func adminPasswordHash() []byte {
	pw := os.Getenv("ADMIN_PASSWORD")
	if pw == "" {
		log.Println("ADMIN_PASSWORD is not set, so admin login is disabled")
		return nil
	}
	h, err := auth.HashPassword(pw)
	if err != nil {
		log.Fatalf("ADMIN_PASSWORD: %v", err)
	}
	return h
}
