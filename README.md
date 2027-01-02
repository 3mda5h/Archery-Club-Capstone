# Arrowscore: OSU Archery Club Scoring App

A scoring web app and database for the Oregon State University Archery Club. Members pick their name, join an event, enter raw arrow scores on their phone and submit them; officers manage members, events and security settings from an admin page.

> **Status: early development.** The pages, officer login and scorecard submission work end to end against Supabase, but several pieces still use test values. See [What works today](#what-works-today).

## Contents

- [Project goals](#project-goals)
- [What works today](#what-works-today)
- [Tech stack](#tech-stack)
- [Quickstart (Windows)](#quickstart-windows)
- [Quickstart (Linux)](#quickstart-linux)
- [Usage](#usage)
- [Database](#database)
- [Testing](#testing)
- [Deployment](#deployment)
- [Project structure](#project-structure)
- [Documentation](#documentation)
- [Contributing](#contributing)

## Project goals

### Front end

- **Public, mobile-first scoring pages.** Members select a competition, enter their raw arrow scores, view past scores and their running average, and see where they place on a club-wide leaderboard for each competition.
  - **No individual accounts**, to keep friction low. Instead, members can add themselves with a shared password told to them at practice, with rate limiting against brute force, submissions is only possible while an officer has opened an event and with the correct random event code, and pages are kept out of search engines.
  - **Double scoring** (stretch goal, not implemented yet): each archer can be scored by two other archers to catch mistakes or cheating, so the UI must make it easy to switch between several scorecards.
  - **Offline resilience**: scores and selections are cached in the browser in case the connection drops or the page reloads, and the member's name is remembered long term.
  - **Lightweight** pages that load quickly on a weak outdoor cell connection.
- **Officer admin page**, protected by a separate officer password and rate limiting: create and open/close events, add and bulk-remove members, correct submitted scores, change the member and admin passwords, and manage other settings.

### Back end

- Server-side logic for team-making, competition-specific scoring, leaderboards, averages, pin achievements, etc.
- A relational database that maps members to their scorecards for every event they have taken part in.

### General

- **Configurable from the UI**, so future officers with no technical background can adapt it to current competition rules.
- **Stable, cheap hosting** that future officers can keep running: Vercel for the server and Supabase for the database, under club-owned accounts.

## What works today

| Area | State |
|-|-|
| Home page (`/`) | Pick your name and enter an event code, which is checked before the scorecard opens. Also has member sign-up requests (needs the member password) and a link to a practice scorecard. |
| Scorecard page (`/scorecard.html`) | Enter arrow scores by end, with the draft saved in the browser. Shows the tournament name for tournaments. |
| Practice scorecard (`/scorecard.html#practice`) | Score without a name or event code. Saved only in the browser and can't be submitted. |
| Scorecard API | Saves the scorecard and ends to the event matching the code, in one transaction. Bow, distance and target size are still **hard-coded test values** in `internal/scorecards/scorecards.go`. |
| Event API | Checks event codes and returns public event info. Codes can be generated in Go but must be added to the database by hand. |
| Officer login (`/admin.html`) | Working: bcrypt-checked password, 8-hour HttpOnly cookie, 5 wrong tries per IP per 15 minutes. Sessions are kept in the database, although rate limit counters are not. Details in [docs/auth.md](docs/auth.md). |
| Admin tools | Officers can approve or reject member requests. Event management is not built yet. |
| Leaderboards, averages | Not built yet. |

## Tech stack

- **Backend:** Go (standard-library `net/http`), [`pgx`](https://github.com/jackc/pgx) for Postgres
- **Frontend:** plain HTML, CSS and JavaScript in `public/`, no build step. This is subject to change. 
- **Database:** PostgreSQL on [Supabase](https://supabase.com)
- **Hosting:** [Vercel](https://vercel.com) (server and static pages)
- **CI:** GitHub Actions (`go vet`, `go test`, `node --tes`), Vercel preview deployment, and CodeRabbit AI review on pull requests

## Quickstart (Windows)

These steps take you from a clean clone to a running local server on Windows 10 or 11. Commands are for **PowerShell** (press <kbd>Win</kbd>, type `PowerShell`, press <kbd>Enter</kbd>). On Linux, see [Quickstart (Linux)](#quickstart-linux).

### 1. Install Git and Go

The quickest way is with `winget`, which ships with Windows 10 (1809+) and Windows 11:

```powershell
winget install --id Git.Git -e
winget install --id GoLang.Go -e
```

Alternatively, download and run the installers from [git-scm.com](https://git-scm.com/download/win) and [go.dev/dl](https://go.dev/dl/) (pick `windows-amd64.msi`, or `windows-arm64.msi` on ARM laptops), accepting the defaults.

**Close and reopen PowerShell** after installing so the new `PATH` takes effect, then check both tools:

```powershell
git --version
go version
```

`go version` should print `go1.26.8` or newer. If you already have Go 1.21 or later, that's fine: the first time you run the project, Go downloads the toolchain version that `go.mod` asks for (this needs an internet connection).

### 2. Clone the repository

```powershell
cd $HOME\Documents
git clone https://github.com/3mda5h/Archery-Club-Capstone.git
cd Archery-Club-Capstone
```

### 3. Create your `.env` file

The server reads its settings from a `.env` file in the repository root. It is gitignored and must never be committed.

```powershell
Copy-Item .env.example .env
notepad .env
```

Fill in:

| Variable | Required? | What it is |
|-|-|-|
| `DATABASE_URL` | **Yes.** The server exits at startup without it. | Supabase Postgres connection string. In Supabase: **Connect → Transaction pooler** (port `6543`). Ask a teammate for the database password through the team's private channel. |
| `ADMIN_PASSWORD` | No | Password officers use on `/admin.html`. Use a long passphrase (72 bytes max). If unset, admin login is disabled. |
| `MEMBER_PASSWORD` | No | Password members use to add their name to the database. Use a long passphrase. If unset, members cannot be added |

### 4. Run the server

From the repository root (the folder containing `main.go`):

```powershell
go mod download
go run .
```

`go mod download` fetches dependencies and is only needed once (it needs internet). When the server is up it prints:

```
connected to database
listening on http://localhost:4000
```

If you see `database: DATABASE_URL is not set` or `connect to database: ...`, check the value in `.env`. If `ADMIN_PASSWORD` is missing, the server also warns that admin login is disabled.

The first time, **Windows Defender Firewall** may ask whether to allow the program to communicate on networks. For local development you can click **Cancel**; `localhost` still works.

### 5. Open the app

Go to [http://localhost:4000](http://localhost:4000). You should see the **Arrowscore** page with a name drop-down, an event code box and a **Join** button. Pick any name, type any event code and press **Join** to reach the scorecard.

To stop the server, click in the PowerShell window and press <kbd>Ctrl</kbd>+<kbd>C</kbd>.

## Quickstart (Linux)

These steps work on any modern distribution. Run the commands in a terminal.

### 1. Install Git and Go

Install Git with your package manager:

```bash
sudo apt install git        # Debian, Ubuntu, Mint
sudo dnf install git        # Fedora
sudo pacman -S git          # Arch
```

For Go, you need **1.21 or newer**. With 1.21+, Go downloads the exact version that `go.mod` asks for the first time you run the project (this needs internet). Distribution packages are fine if they're new enough (`sudo apt install golang-go`, `sudo dnf install golang` or `sudo pacman -S go`), but some, such as Debian 12's, are older than 1.21. To check or to be safe, install the official release from [go.dev/dl](https://go.dev/dl/) instead (use `linux-arm64` in place of `linux-amd64` on ARM machines):

```bash
curl -LO https://go.dev/dl/go1.26.8.linux-amd64.tar.gz
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go1.26.8.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.profile
source ~/.profile
```

Check both tools:

```bash
git --version
go version
```

### 2. Clone the repository

```bash
git clone https://github.com/3mda5h/Archery-Club-Capstone.git
cd Archery-Club-Capstone
```

### 3. Create your `.env` file

```bash
cp .env.example .env
nano .env        # or any editor you like
```

Fill in `DATABASE_URL` (required) and optionally `ADMIN_PASSWORD`. They're the same settings as on Windows; see the [table in the Windows steps](#3-create-your-env-file).

### 4. Run the server

From the repository root:

```bash
go mod download
go run .
```

You should see `connected to database` and then `listening on http://localhost:4000`. If you see a `database:` error instead, check the value of `DATABASE_URL` in `.env`.

### 5. Open the app

Go to [http://localhost:4000](http://localhost:4000) in your browser. You should see the **Arrowscore** page with a name drop-down, an event code box and a **Join** button. Press <kbd>Ctrl</kbd>+<kbd>C</kbd> in the terminal to stop the server.

## Running the tests

CI runs all tests automatically on every push and pull request, so you don't have to run them by hand. Running them locally first is optional, but it is faster than waiting for the check to finish. Run both commands from the repository root (the folder containing `main.go`).

**Go tests** (no extra install needed):

```powershell
go test ./...
```

**JavaScript tests** (need [Node.js](https://nodejs.org) 22 or newer; install with `winget install OpenJS.NodeJS.LTS`, then close and reopen PowerShell):

```powershell
node --test "tests/js/*.test.js"
```

Keep the quotes around the JavaScript path. Node is only needed for these tests, not to run the app.

## Usage

### Pages

| Local URL | Page | File |
|-|-|-|
| `http://localhost:4000/` | Home: choose your name and join an event | `public/index.html` |
| `http://localhost:4000/scorecard.html` | Score entry and submission | `public/scorecard.html` |
| `http://localhost:4000/admin.html` | Officer login | `public/admin.html` |

Locally, include the `.html` extension. In production, Vercel's `cleanUrls` setting means `/scorecard` and `/admin` also work.

### API

Request and response bodies are JSON. Error responses from the members and admin endpoints are `{"error": "..."}`; errors from the events and scorecards endpoints are plain text.

| Method & path | Access | Purpose | Request body | Returns |
|-|-|-|-|-|
| `POST /api/scorecards` | public, needs a valid event code | Save a scorecard to the code's event. Each end must have 3 to 6 arrows with values 0-10, and the member must exist. | `{"member_id": 1, "event_code": "...", "ends": [{"arrows": [10, 9, 8], "total_x": 1}, ...]}` | `201` `{"id", "final_score"}`<br>`400` invalid data or unknown member<br>`401` wrong event code<br>`500` server error |
| `POST /api/events/check-code` | public | Check an event code before opening a scorecard. The code is not case-sensitive. | `{"event_code": "..."}` | `200` `{"event_id"}`<br>`400` invalid JSON<br>`401` wrong code<br>`500` server error |
| `GET /api/events/{id}` | public | Get an event's public info. `details` is the event's `tournament`, `league_comp`, or `pinshoot` row. Cached for 60 seconds. | none | `200` `{"event_type", "details"}` (`details` is `null` if there is no row)<br>`400` invalid ID<br>`404` no such event<br>`500` server error |
| `GET /api/members` | public | List members, without full names. Cached for 60 seconds. | none | `200` `[{"id", "display_name"}]`<br>`500` server error |
| `POST /api/members/request` | public, needs the member password | Request to be added to the database. | `{"full_name", "display_name", "password"}` | `201` `{"ok": true}`<br>`400` invalid names or JSON<br>`401` wrong password<br>`409` display name taken<br>`500` server error |
| `POST /api/admin/login` | public | Officer login. Sets a login cookie. | `{"password"}` | `204` logged in<br>`401` wrong password<br>`429` rate limited<br>`503` no admin password set |
| `POST /api/admin/logout` | public | Officer logout. | none | `204` logged out |
| `GET /api/admin/me` | officer | Check whether the officer login is still valid. | none | `204` valid<br>`401` not logged in or expired |
| `GET /api/admin/pending` | officer | List pending member requests. | none | `200` `[{"id", "full_name", "display_name"}]`<br>`401` not logged in |
| `POST /api/admin/pending/{id}/approve` | officer | Approve a request and add the member. | none | `204` approved<br>`400` invalid ID<br>`401` not logged in<br>`404` no longer pending<br>`409` display name taken |
| `POST /api/admin/pending/{id}/reject` | officer | Reject and delete a request. | none | `204` rejected<br>`400` invalid ID<br>`401` not logged in<br>`404` no longer pending |

Response codes for the admin endpoints are in [docs/auth.md](docs/auth.md). All `POST` endpoints reject cross-site requests (CSRF protection via Go's `http.CrossOriginProtection`).

### How the server decides what to serve

`main.go` checks the `PORT` environment variable. Vercel sets it in production; on your machine it's normally unset, so the server listens on port **4000** and serves the `public/` folder itself. In production, Vercel serves `public/` and the Go server only handles `/api/...`. The same check turns on secure (HTTPS-only) cookies and reading the client IP from `X-Forwarded-For` in production.

## Database

The database is Postgres on Supabase. The main tables are `member`, `event`, `preset`, `scorecard` and `end` (one row per end, up to six arrow columns).

- [`db/schema.sql`](db/schema.sql) is the full current schema, for reference.
- [`db/migrations/`](db/migrations/) holds numbered changes. Each `NNN_name.sql` has a matching `NNN_name.down.sql` that reverses it.
- Migrations are run **by hand**, in numeric order, in the Supabase SQL Editor or with `psql`. To roll back, run the down files in reverse order.
- Schema changes go in a new numbered migration (with a tested down file), never by editing an existing one.

The scorecard endpoint currently expects an event with id `1` and a member with `display_name = 'emily'` to exist.

## Testing

```powershell
go vet ./...
go test ./...
```

To run one package or one test:

```powershell
go test ./internal/auth
go test ./internal/auth -run TestNew_AppliesDefaults
```

CI ([`.github/workflows/test.yml`](.github/workflows/test.yml)) runs `go vet ./...` and `go test -race ./...` on every push and pull request. The race detector needs a C compiler. On Linux, install `gcc` (for example `sudo apt install gcc`) and run `go test -race ./...` locally to match CI. On Windows it's easiest to leave `-race` to CI.

## Deployment

- **Vercel** builds and hosts the app from `main`. Every pull request gets a preview deploy through Vercel's GitHub integration.
- Set `DATABASE_URL` and `ADMIN_PASSWORD` as Vercel environment variables. Never put real values in the repo.
- [`vercel.json`](vercel.json) adds `X-Robots-Tag: noindex, nofollow` to every response so the site stays out of search engines, and a short cache time for `/assets/`.
- **Rollback:** promote the previous Vercel deployment. A deploy rollback does not undo a database migration; run the matching down migration if needed.

More detail, including hosting risks such as Supabase's free tier pausing after a week of inactivity, is in [docs/design.md](docs/design.md#deployment) and [docs/risks.md](docs/risks.md).

## Project structure

.
├── main.go                  # Entry point: loads .env, connects to the DB, registers routes
├── internal/
│   ├── auth/                # Officer login, admin cookie, per-IP rate limiting (+ tests)
│   ├── db/                  # Postgres connection pool setup
│   ├── events/              # Event codes and public event info (+ tests)
│   ├── members/             # Member list, member add requests, officer approval (+ tests)
│   └── scorecards/          # POST /api/scorecards (+ tests)
├── public/                  # Static pages served to browsers
│   ├── index.html           # Home / join page
│   ├── scorecard.html       # Score entry and practice scorecard
│   ├── admin.html           # Officer login and member approval
│   └── assets/              # CSS and JS for each page
├── tests/js/                # Front-end scoring tests
├── db/
│   ├── schema.sql           # Current full schema (reference)
│   └── migrations/          # Numbered up/down migrations
├── docs/                    # Requirements, design, auth and risk docs, plus RFCs
├── .github/workflows/       # Automated tests
├── .env.example             # Every environment variable, with placeholders
├── vercel.json              # Vercel config (clean URLs, noindex, caching)
├── agents.md                # Project context to paste into AI tools
├── coderabbit.yaml          # CodeRabbit review config
└── contributing.md          # Team workflow and Definition of Done

## Documentation

- [docs/requirements.md](docs/requirements.md): problem statement and functional/non-functional requirements
- [docs/design.md](docs/design.md): architecture, data model, interfaces and deployment
- [docs/auth.md](docs/auth.md): officer login, rate limiting and the auth API
- [docs/risks.md](docs/risks.md): ranked project risks and external prerequisites
- [agents.md](agents.md): short project context for AI coding assistants

## Contributing

See [contributing.md](contributing.md) for branching, commit message format (Conventional Commits), pull request review and the Definition of Done.

- Bugs and feature requests: open a GitHub issue
- Questions about the code: open a GitHub discussion
- Questions about the OSU Archery Club: archery@oregonstate.edu
- Primary long-term maintainer: [3mda5h](https://github.com/3mda5h)
