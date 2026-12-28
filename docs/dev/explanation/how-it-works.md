# How the bot works today

> For a developer picking up the code. The target architecture is in `guidelines/architecture.md`; this page describes what exists now.

## Startup

`main` parses the `-dates` flag (one or more `YYYY-MM-DD` dates, comma-separated or repeated), then `config.Load` validates the dates and the environment. Invalid or missing dates stop the program with a non-zero exit. The first log line, `watching`, carries the sorted list of dates and the built-in ntfy topic (`config.NtfyTopic`).

## One poll

`main` runs `poll` once at start and then every `POLL_INTERVAL`.

1. `primecinemas.Client.Showtimes` sends one `GET` to the showtimes feed (`SHOWTIMES_URL`, by default `https://beltron.primecinemas.com.bo/gomm_cinema/online/get_data2`) and reads the last 8 MB at most. The feed is public: no login, no cookie, no token.
2. The response is an object keyed by *programación* id. `parseFeed` walks each programación's movies and each movie's showtimes, keeps the movie name, the start time (`start_datetime`, `2006-01-02 15:04:05`), the room id (`cinema_room_id`) and the format (`tipo`), and returns them sorted by start time. A day with no functions has no programación and simply yields nothing.
3. For each target date, `watch.Evaluate` counts the showtimes whose start falls on that date and decides whether to notify. The rule is "on sale now, not on sale in the previous poll". The previous poll comes from the state file entry for that date. Each date is logged, notified and saved independently.
4. If the decision is to notify, `notify.Ntfy.Send` posts the message to the built-in topic on `<NTFY_SERVER>` with `Priority: high`, so FCM asks Android to wake the phone in Doze mode, and with the count and up to five examples like `JUMANJI: EL MUNDO REAL - 2D Dob 10:00 (sala 3) 2D`. The state is saved only after a successful send, so a failed push is retried on the next poll.
5. Any error logs one line at `Error` and the loop continues. A malformed or unreadable `start_datetime` is an error, not a skipped row, because it means the feed changed.

Each poll log line carries `date`, `rows` (showtimes in the feed), `matches` (showtimes on that target date), `on_sale`, and `earliest` (the first start time in the feed). `log/slog` prints a timestamp on every line.

## State file

`STATE_FILE` (default `state.json`) holds one entry per target date: `on_sale`, `count`, `notified_at`. Deleting it only risks one repeated notification.

## Trying it without the live site

`SHOWTIMES_URL` and `NTFY_SERVER` are plain URLs, so both sides can point at local servers. `internal/primecinemas/testdata/get_data2.json` is a trimmed copy of a real response, and the tests in `internal/primecinemas` and `internal/notify` show the two minimum shapes: a JSON feed, and any endpoint that accepts a `POST` with a `Title` header.

## Known limits

- The feed takes no venue parameter and the site serves one venue (Cochabamba Hupermall), so every row is assumed to belong to it.
- `cinema_room_id` is a number; there is no room-name table, so the notification says "sala 3".
- The ecommerce page itself needs a login. The bot does not open it and does not need an account.
