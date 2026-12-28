# Architecture

> The intended architecture of this system — the structure to build toward and maintain — plus the project's canonical vocabulary. It is a standing document of intent: it changes when the target architecture or the vocabulary changes, not with every feature. It does not describe the current implementation (that is `docs/dev/explanation/`) nor how code is written (`code_style.md`). Disagreements between code, `docs/` and `guidelines/` are resolved as in `guidelines/documentation.md`.

## Components

One binary, `cmd/cinema-bot`, built from small packages under `internal/`:

| Component | Responsibility |
|---|---|
| `config` | Read and validate the command-line dates and environment variables once at start. Holds the built-in ntfy topic. |
| `primecinemas` | Fetch the current showtimes from the site's feed. The only code that knows the feed's HTTP and JSON details. |
| `watch` | Decide whether the target date has showtimes, and whether that is news. Holds no I/O. |
| `state` | Load and save the small JSON file that remembers what was already notified. |
| `notify` | Publish one message to ntfy. |
| `main` | Wire the parts together, run the poll loop, log. |

## Boundaries

- Only `primecinemas` talks HTTP to the cinema site; only `notify` talks to ntfy.
- `watch` is pure logic over a list of showtimes and the previous state. It returns a decision (`notify` or `silent`), never performs it.
- `state` owns the file format; no other package reads the file.
- `config` is the only place that reads `os.Getenv`. `main` parses the `-dates` flag and passes the raw values to `config`.

## Data flow

1. `main` loads `config`, then the `state` file.
2. Every `POLL_INTERVAL`, `main` calls `primecinemas.Client.Showtimes`: one `GET` to the showtimes feed, with no session and no credentials.
3. The showtimes go to `watch` once per target date, together with that date and the previous state entry for it.
4. If the decision is `notify`, `main` calls `notify.Send` and, on success, saves the new state.
5. Errors at any step are logged and the loop continues with the next tick.

## Data & persistence

No database. One JSON file (`STATE_FILE`, default `state.json`) with one entry per target date:

```json
{"dates": {"2026-12-31": {"on_sale": true, "notified_at": "2026-12-26T18:04:05Z", "count": 7}}}
```

`on_sale` is the last observed result. It exists only to suppress duplicate notifications and to detect a date going away and coming back. Deleting the file is always safe.

## External dependencies

- `https://beltron.primecinemas.com.bo/gomm_cinema/online/get_data2` — the showtimes feed, read by the site's own `/ecommerce/` page. Public: no login, cookie or token. It returns one entry per *programación* (a day with functions), each holding its movies, and each movie its showtimes with room, start time and format. The page `/ecommerce/` itself needs a login, but the bot does not read it.
- `https://primecinemas.com.bo` — the public site, used only for the link in the notification.
- `https://ntfy.sh` — push service. One HTTP POST per notification; the phone app subscribes to the built-in topic.

## Key constraints

- Standard library only. A third-party module needs a written reason in the plan that introduces it.
- The bot is read-only towards the cinema site: no reservations, no purchases.
- A failing cycle must never stop the loop. The bot holds no site credentials, so none can be logged.
- One request per poll, one poll per interval. The feed needs no session, so there is no cookie or login state to keep or expire.
- The feed is decoded into typed fields (`start_datetime`, movie `name`, room id, `tipo`). A field the code needs but cannot read is an error, logged and retried on the next poll; the bot never guesses a new layout.

## Glossary

| Term | Meaning in this project | Notes |
|---|---|---|
| Showtime | One entry of the site's showtimes list: a function of a movie at the venue on a date. Not a ticket, seat or reservation. | Called `función` on the site; the code and docs use "showtime". |
| Target date | A date the owner wants to buy for, given with the `-dates` flag. Not today's date and not a range. | One or more per running instance, each with its own state entry and notification. |
| Poll | One request to the showtimes feed. | The unit that `POLL_INTERVAL` spaces out. |
| Notification | One push message published to ntfy. | Sent once per appearance of the target date. |
| Programación | The feed's unit for one day that has functions, with its movies and their showtimes. | Called `programación` on the site. A day with no functions is absent from the feed. |

**Terms to avoid:** "booking" and "purchase" — the bot never does them; say "buy" only for what the owner does by hand. "Scraping" — the bot calls the site's own showtimes endpoint.
