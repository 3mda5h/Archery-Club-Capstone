# Contributing Guide

How to set up, code, test, review, and ship changes so they meet our Definition of Done.

## Code of Conduct

We follow the OSU Student Code of Conduct and the Inclusion Norms in our team charter. Assume good intent, and critique code and ideas rather than people. Bring concerns to the Project Manager (PM) first. If outside input is needed, contact the instructors.

## Development setup

Follow the Quickstart in [README.md](README.md) (install Git and Go, clone, `go run .`), then:

- **Environment variables:** copy `.env.example` to `.env` and fill it in. `.env` is gitignored and must never be committed. When you add a variable, add it to `.env.example` with a placeholder value only.
  - `ADMIN_PASSWORD`: any long passphrase (max 72 bytes). It is the admin page login on your machine.
  - `DATABASE_URL`: the Supabase Postgres connection string. In Supabase go to Connect → Transaction pooler (port 6543). Ask a teammate for the database password.
- **Sharing credentials:** only through the team's private channel. Never put them in the repo or any AI tool.
- **Run locally:** `go run .`, then open http://localhost:4000.
- **Node.js:** needed only for the front-end linter and formatter commands below.
- **AI context:** `agents.md` describes the architecture and goals. Paste it at the start of a chat LLM session, and keep it current.

## Local checks

Go (CI runs `go vet` and `go test -race` on every push and PR, per `.github/workflows/test.yml`):

- Tests: `go test -race ./...`
- Single test: `go test -run TestName ./path/to/package`
- Vet: `go vet ./...`
- Format check: `gofmt -l .` (no output means clean)
- Format fix: `gofmt -w .`

If `-race` fails on Windows because no C compiler is installed, use `go test ./...` locally. CI still runs `-race`.

Front end (`public/`):

Note: Our team has not yet settled on a formatter and linter as of 12/6/2026. However, we will likely use these below. 

- Format:   `npx prettier --check public` (fix with `--write`)
- JS lint: `npx eslint public`
- CSS lint: `npx stylelint "public/**/*.css"`
- HTML lint: `npx htmlhint "public/**/*.html"`
- Scorecard Tests: `node --test "tests/js/*.test.js"` (the JS tests need Node 22+; see README)

Add each tool's config file at the repo root in the PR that introduces it. Do not disable a lint rule inline without a comment explaining why.

## Branches and commits

- **Default branch:** `main`. It is protected and must always be demo-ready. Every push to `main` auto-deploys to Vercel.
- **Branch names:** `initials/issue-number-short-description`, e.g. `em/22-fix-scoring-ui`. Keep branches under about a week.
- **Syncing:** rebase onto the latest `main` before opening a PR and again if `main` moves. Never rebase a branch someone else is working on.
- **Direct pushes:** only for trivial changes (a typo, a README line). Anything else goes through a PR.
- **Commits:** Conventional Commits, `type(scope): summary`, imperative mood, under about 72 characters. Types: `feat`, `fix`, `docs`, `test`, `refactor`, `style`, `chore`, `ci`. Example: `fix(scoring): break ties by number of Xs`.
- **Issues:** reference them in the body or footer, e.g. `Fixes #34`.

## PRs and review

- **Opening:** the description says what changed and why, how to test it, the linked issue, and confirms the Definition of Done. Keep PRs under about 400 changed lines. Use a draft PR until it is ready. Do not merge code you have not read or cannot explain.
- **PR title:** must follow the commit convention, because we squash-merge.
- **Approvals:** at least 1, from someone other than the author. All conversations must be resolved and checks green.
- **Review time:** first response within 48 hours for small PRs and 4 days for large ones. Say so in Discord if you can't.
- **Reviewing:** check correctness, tests, readability, and docs. Be specific and kind. The author responds to or resolves every thread. CodeRabbit (`coderabbit.yaml`) is a supplement and never replaces human review.
- **Merging:** the author squash-merges and deletes the branch.
- **Undoing a bad deploy:** revert the change in a PR. The merge redeploys automatically.

## Definition of Done

A change merges only when every check passes.

| Check                                                                                     | Enforced by                 | Status                 |
| ----------------------------------------------------------------------------------------- | --------------------------- | ---------------------- |
| `go test -race` passes                                                                    | CI job `test`               | Active                 |
| `go vet` is clean                                                                         | CI job `test`               | Active                 |
| Formatting and lint are clean                                                             | Local commands above        | Planned: not yet in CI |
| 1 approval from a non-author, all conversations resolved                                  | Branch protection on `main` | Active                 |
| AI code review                                                                            | CodeRabbit                  | Active                 |
| No known vulnerable dependencies                                                          | Dependabot                  | Planned                |
| No secrets committed                                                                      | Author and reviewer check   | Active                 |
| Docs updated (README, `docs/`, `agents.md`) when behavior, setup, or architecture changes | Reviewer                    | Active                 |
| Author and reviewer understand all of the code                                            | Reviewer                    | Active                 |


If you find a secret in the repo, treat it as leaked: rotate it immediately, tell the team, then clean it from history. Report vulnerabilities privately to the Quality Owner or PM (Discord DM), not in a public issue.

## Where other work lives

Every contributor lands at least one accepted piece of work per sprint. If you can't, say so in Discord before the sprint ends.

| Work | Where it lives | Accepted when |
| --- | --- | --- |
| Code, tests, docs | The repo | A merged PR that meets the Definition of Done |
| Planning, research, design, triage | GitHub Issues and the project board | The PM closes the issue or acknowledges the linked deliverable |
| Partner work (requirements, demos, feedback from the OSU Archery Club) | The shared partner channel | The partner has responded and the PM has logged it on the board |

The PM triages new issues weekly at the Tuesday meeting. Every issue needs a clear description and acceptance criteria.

## Getting help

- Questions about the code: open a GitHub Discussion, or ask in Discord if you're on the team.
- Bugs and feature requests: open an issue.
- Questions about the OSU Archery Club: [archery@oregonstate.edu](mailto:archery@oregonstate.edu).
- Expect an answer within 72 hours. The primary long-term maintainer is 3mda5h.
