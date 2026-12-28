# Testing

> What gets tested, how, and with what tooling, including what must be covered before a change counts as done. It covers testing philosophy and setup — not a log of the tests that currently exist.

## Philosophy

Test the logic that can be wrong in a way the owner would never notice: the decision to notify, the date matching, the state file and the response parsing. No automated end-to-end test against the live cinema site: its data changes every day. There is one opt-in integration test (`integration` build tag, in `cmd/cinema-bot`) that asks a person for a date, polls the real feed once and, when showtimes exist, publishes the notification to ntfy on `NTFY_TEST_TOPIC`; it is the manual live check, and it uses a separate topic from the bot's built-in topic.

## Tooling

Go's `testing` package and `net/http/httptest`. No mock libraries and no coverage tooling beyond `go test -cover`.

## Levels of coverage expected

- New decision logic (`watch`) needs table-driven unit tests, including empty results, a different date, a repeated result and a date that disappears and returns.
- New HTTP behaviour (`primecinemas`, `notify`) needs a test against `httptest.Server`, covering at least one success and one HTTP error.
- New configuration or parsing needs a unit test for the accepted and rejected inputs.
- A change that only touches logging, wiring or docs needs no new test.

## Running tests

`go test ./...` runs everything with no network access. Tests that would need the real site use recorded JSON payloads in `testdata/` instead.

The live check is opt-in: `go test -count=1 -tags integration ./cmd/cinema-bot -run TestLiveShowtimes -v` after loading `.env` into the shell. It reads `NTFY_TEST_TOPIC` and prints the test topic so the phone can subscribe, reads a date from the terminal, calls the real feed and publishes the notification to `NTFY_TEST_TOPIC` when the date has showtimes. It prints the notification text, a message saying no showtimes were found, or the fetch or push error. It does not touch the state file.
