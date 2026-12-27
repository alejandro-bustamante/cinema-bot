# Code Style

> Conventions and patterns for writing code in this project: language, formatting, naming, module structure, error handling. It covers *how* code is written — not what the code currently does (`docs/dev/`) and not how the system is structured at a high level (`architecture.md`).

## Language

Everything in English: docs, plans, comments, commit messages, identifiers and log messages. The site's own Spanish terms appear only as string literals used to match the site's output.

## Formatting & tooling

`gofmt` (enforced by convention, run it before finishing), `go vet ./...` as the lint step. No linter configuration file and no formatter other than the standard one.

## Naming conventions

- Packages: short lowercase nouns (`config`, `primecinemas`, `notify`, `watch`, `state`).
- Exported names carry the package name's meaning once: `primecinemas.Client`, `notify.Notifier`, `state.Store`.
- Interfaces describe behaviour and are declared by the consumer, not the provider: `watch.Lister`, `watch.Notifier`, `watch.StateStore`.
- Domain terms follow the Glossary in `architecture.md`: `showtime`, `target date`, `poll`.

## Module/file structure

```text
cmd/cinema-bot/main.go   flag/env parsing, wiring, loop, logging
internal/config/         Config struct, Load from environment
internal/primecinemas/   Client: login, showtimes, DataTables parsing
internal/watch/          Decision logic, no I/O
internal/state/          JSON file store
internal/notify/         ntfy publisher
```

`main.go` stays thin: wiring and the loop only. Anything testable lives in `internal/`.

## Error handling

- Return errors; do not `panic` outside `main` and tests.
- Wrap with context: `fmt.Errorf("login: %w", err)`.
- `main` logs an error for a failed cycle with `slog.Error` and continues. Only invalid configuration stops the program, with a non-zero exit.
- HTTP failures include the status code. Response bodies are never put in errors unless they are short and carry no credentials.

## Security & secrets

- Credentials, ntfy topics and tokens come from environment variables only. An untracked `.env` file is fine; it is listed in `.gitignore`.
- Never log a password, token or login request body. Log the user name at most.
- Cookies live in memory only (`http.CookieJar`), never on disk.
- All site requests use HTTPS with the standard client and a timeout.

## Patterns to follow

- Deterministic logic takes its inputs as arguments: `watch.Evaluate(rows, date, prev)`; time comes from an injected `now func() time.Time` where it matters.
- Interfaces are small (one or two methods) and defined where they are used.
- Table-driven tests with `net/http/httptest` for HTTP behaviour.

## Patterns to avoid

- Global mutable state and package-level clients.
- `time.Sleep` for scheduling inside packages other than `main`.
- Custom `init()` functions, reflection-based decoding of the site response, and HTML scraping when the JSON endpoint works.
- Retry loops with backoff inside one cycle; the loop itself is the retry.
