# AGENTS.md

Read `guidelines/workflow.md` before making any change.

## Purpose

Watches the Prime Cinemas Bolivia website and sends a push notification to the owner's phone when showtimes for a chosen date go on sale, so the owner can buy good seats before they run out.

## Brief

### Target user

One person: the project owner, who goes to Prime Cinemas Cochabamba (Hupermall, Av. Pando y Portales). The owner runs the bot at home, picks a date, and waits for a phone alert.

### Scope

A single Go binary, standard library only, that:

- reads the site's public showtimes feed, with no account or login;
- asks the feed for the current showtimes about once per minute;
- checks whether any showtime exists for each target date given at startup;
- sends one push notification through `ntfy.sh` when showtimes for that date first appear, and again only if they disappear and come back;
- writes structured logs and keeps a small state file so a restart does not repeat a notification.

The target dates are passed as a command-line flag (`-dates`). Other configuration lives in environment variables: poll interval, feed URL, state file, ntfy server and token. The ntfy topic is built into the binary.

The bot builds as one static binary, copied and run directly on the owner's home server or NAS. No container is needed.

### Non-goals

- Buying tickets, choosing seats, or holding reservations. The owner buys, by hand.
- A web interface, status page, or dashboard. The phone notification is the only output.
- Several users, accounts, or venues. One owner, one account, one venue (Cochabamba Hupermall).
- A database, a message queue, or a scheduler service.
- A CI/CD pipeline. The image is built by hand.
- Solving CAPTCHAs, evading rate limits, or any other circumvention of the site.
- Third-party Go libraries unless the standard library genuinely cannot do the job.

### Success criteria

- One poll fetches the showtimes feed and logs the row count. Checked in the logs.
- When the endpoint starts returning a row for the target date, the owner's phone gets the ntfy notification within two poll cycles. Checked by hand once, then with a local fake server in tests.
- A second poll with the same result sends no second notification. Checked with the state file and tests.
- The bot tolerates a failed poll: it logs the error and tries again on the next cycle instead of exiting.
- The static binary runs on the owner's server with only the `-dates` flag and the environment variables it needs.

## Commands

- Build: `go build ./...`
- Test: `go test ./...`
- Lint: `go vet ./...`
- Run: `go run ./cmd/cinema-bot -dates 2026-12-31`

## Critical constraints

- Never commit credentials or tokens. They come only from environment variables or an untracked `.env` file. The ntfy topic is public and built into the binary.
- Never buy a ticket, start a reservation, or write to the cinema account. The bot reads only.
- Poll no more often than every 30 seconds, and never make more than two HTTP requests per cycle.
- Never bypass a login, CAPTCHA or access control. If the site changes, the bot reports an error; it does not work around it.

## Where to find things

| Need | Location |
|---|---|
| Project brief: problem, user, scope, non-goals, success criteria | This file, above |
| Method: source of truth, workflow, standing rules | `guidelines/workflow.md` |
| System architecture, boundaries, data flow, glossary | `guidelines/architecture.md` |
| Code conventions, language, patterns, error handling | `guidelines/code_style.md` |
| Testing philosophy and tooling | `guidelines/testing.md` |
| Non-functional requirements: availability, security, politeness | `guidelines/non_functional.md` |
| How documentation is organized and maintained | `guidelines/documentation.md` |
| How the code currently works (developer-facing) | `docs/dev/` |
| Active implementation plans (completed plans live only in git history) | `plans/<slug>/plan.md` |
