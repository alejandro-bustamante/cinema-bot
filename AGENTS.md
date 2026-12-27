# AGENTS.md

Read `guidelines/workflow.md` before making any change.

## Purpose

Watches the Prime Cinemas Bolivia website and sends a push notification to the owner's phone when showtimes for a chosen date go on sale, so the owner can buy good seats before they run out.

## Brief

### Target user

One person: the project owner, who goes to Prime Cinemas Cochabamba (Hupermall, Av. Pando y Portales). The owner runs the bot at home, picks a date, and waits for a phone alert.

### Scope

A single Go binary, standard library only, that:

- logs in to `primecinemas.com.bo` with a dedicated bot account;
- asks the site for the current showtimes about once per minute;
- checks whether any showtime exists for the configured target date;
- sends one push notification through `ntfy.sh` when showtimes for that date first appear, and again only if they disappear and come back;
- writes structured logs and keeps a small state file so a restart does not repeat a notification.

Configuration lives in environment variables: target date, poll interval, account credentials, ntfy topic.

Packaging into a Docker image happens after the bot works locally, for deployment on a home server or NAS.

### Non-goals

- Buying tickets, choosing seats, or holding reservations. The owner buys, by hand.
- A web interface, status page, or dashboard. The phone notification is the only output.
- Several users, accounts, or venues. One owner, one account, one venue (Cochabamba Hupermall).
- A database, a message queue, or a scheduler service.
- A CI/CD pipeline. The image is built by hand.
- Solving CAPTCHAs, evading rate limits, or any other circumvention of the site.
- Third-party Go libraries unless the standard library genuinely cannot do the job.

### Success criteria

- With valid credentials, one poll logs in, fetches showtimes and logs the row count. Checked in the logs.
- When the endpoint starts returning a row for the target date, the owner's phone gets the ntfy notification within two poll cycles. Checked by hand once, then with a local fake server in tests.
- A second poll with the same result sends no second notification. Checked with the state file and tests.
- The bot tolerates a failed poll: it logs the error and tries again on the next cycle instead of exiting.
- The Docker image runs with the same environment variables on the owner's server.

## Commands

- Build: `go build ./...`
- Test: `go test ./...`
- Lint: `go vet ./...`
- Run: `go run ./cmd/cinema-bot`

## Critical constraints

- Never commit credentials, tokens or the ntfy topic of a private topic. They come only from environment variables or an untracked `.env` file.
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
