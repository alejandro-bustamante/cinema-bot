# Architecture

> The intended architecture of this system — the structure to build toward and maintain — plus the project's canonical vocabulary. It is a standing document of intent: it changes when the target architecture or the vocabulary changes, not with every feature. It does not describe the current implementation (that is `docs/dev/explanation/`) nor how code is written (`code_style.md`). Disagreements between code, `docs/` and `guidelines/` are resolved as in `guidelines/documentation.md`.

## Components

One binary, `cmd/cinema-bot`, built from small packages under `internal/`:

| Component | Responsibility |
|---|---|
| `config` | Read and validate environment variables once at start. |
| `primecinemas` | Log in to the site and fetch current showtimes. The only code that knows the site's HTTP details. |
| `watch` | Decide whether the target date has showtimes, and whether that is news. Holds no I/O. |
| `state` | Load and save the small JSON file that remembers what was already notified. |
| `notify` | Publish one message to ntfy. |
| `main` | Wire the parts together, run the poll loop, log. |

## Boundaries

- Only `primecinemas` talks HTTP to the cinema site; only `notify` talks to ntfy.
- `watch` is pure logic over a list of showtime rows and the previous state. It returns a decision (`notify` or `silent`), never performs it.
- `state` owns the file format; no other package reads the file.
- `config` is the only place that reads `os.Getenv`.

## Data flow

1. `main` loads `config`, then the `state` file.
2. Every `POLL_INTERVAL`, `main` calls `primecinemas.Client.Showtimes`: one login request, then one request to the showtimes endpoint, reusing the cookie from the login.
3. The rows go to `watch`, together with `TARGET_DATE` and the previous state entry for that date.
4. If the decision is `notify`, `main` calls `notify.Send` and, on success, saves the new state.
5. Errors at any step are logged and the loop continues with the next tick.

## Data & persistence

No database. One JSON file (`STATE_FILE`, default `state.json`) with one entry per target date:

```json
{"dates": {"2026-12-31": {"on_sale": true, "notified_at": "2026-12-26T18:04:05Z", "count": 7}}}
```

`on_sale` is the last observed result. It exists only to suppress duplicate notifications and to detect a date going away and coming back. Deleting the file is always safe.

## External dependencies

- `https://primecinemas.com.bo` — WordPress site. Login at `/wp-login.php`; showtimes from `GET /wp-admin/admin-ajax.php?action=datatables_tickets` (plugin `acedevel_my_tickets`), which needs a logged-in session. The response is a DataTables JSON object whose `data` rows the bot reads as text.
- `https://ntfy.sh` — push service. One HTTP POST per notification; the phone app subscribes to the topic.

## Key constraints

- Standard library only. A third-party module needs a written reason in the plan that introduces it.
- The bot is read-only towards the cinema site: no reservations, no purchases.
- A failing cycle must never stop the loop. Credentials are never logged.
- At most two requests per cycle, one poll per interval. No session is kept between polls: each poll logs in again, so a restart or an expired cookie is never stale state.
- The site's showtime rows are read as text, never by column order or field name, because its schema is undocumented and may change.

## Glossary

| Term | Meaning in this project | Notes |
|---|---|---|
| Showtime | One entry of the site's showtimes list: a function of a movie at the venue on a date. Not a ticket, seat or reservation. | Called `función` on the site; the code and docs use "showtime". |
| Target date | The single date the owner wants to buy for, from `TARGET_DATE`. Not today's date and not a range. | One per running instance. |
| Poll | One login request plus one showtimes request. | The unit that `POLL_INTERVAL` spaces out. |
| Notification | One push message published to ntfy. | Sent once per appearance of the target date. |

**Terms to avoid:** "booking" and "purchase" — the bot never does them; say "buy" only for what the owner does by hand. "Scraping" — the bot calls the site's own showtimes endpoint.
