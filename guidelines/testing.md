# Testing

> What gets tested, how, and with what tooling, including what must be covered before a change counts as done. It covers testing philosophy and setup — not a log of the tests that currently exist.

## Philosophy

Test the logic that can be wrong in a way the owner would never notice: the decision to notify, the date matching, the state file and the response parsing. No end-to-end test against the live cinema site: it needs a real account and its data changes every day. The live check is one manual run, seen in the logs.

## Tooling

Go's `testing` package and `net/http/httptest`. No mock libraries and no coverage tooling beyond `go test -cover`.

## Levels of coverage expected

- New decision logic (`watch`) needs table-driven unit tests, including empty results, a different date, a repeated result and a date that disappears and returns.
- New HTTP behaviour (`primecinemas`, `notify`) needs a test against `httptest.Server`, covering at least one success and one HTTP error.
- New configuration or parsing needs a unit test for the accepted and rejected inputs.
- A change that only touches logging, wiring or docs needs no new test.

## Running tests

`go test ./...` runs everything with no network access. Tests that would need the real site use recorded JSON payloads in `testdata/` instead.
