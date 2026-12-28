# cinema-bot

Watches the Prime Cinemas Bolivia site and sends a phone notification when showtimes for a chosen date go on sale. The brief — what it is, who it is for, scope, non-goals and success criteria — is in [`AGENTS.md`](AGENTS.md).

## Getting started

Requirements: Go 1.27 or newer. No third-party packages.

```sh
go build ./...
go test ./...
go vet ./...
go run ./cmd/cinema-bot -dates 2026-12-31
```

The dates to watch are passed with the `-dates` flag, in `YYYY-MM-DD` form. Give one date or several, comma-separated or by repeating the flag:

```sh
./cinema-bot -dates 2026-12-31,2027-01-01
./cinema-bot -dates 2026-12-31 -dates 2027-01-01
```

The ntfy topic is built into the binary and printed in the first log line together with the watched dates. Every log line carries a date and time.

One integration test hits the live showtimes feed and publishes to ntfy on the test topic. It is excluded from `go test ./...` and runs only with the `integration` tag. It prints the test topic, asks for a date and sends the notification. See [`docs/user/how-to/run-live-check.md`](docs/user/how-to/run-live-check.md).

Other configuration is read from the environment (an untracked `.env` file works too when loaded by your shell):

| Variable | Default | Meaning |
|---|---|---|
| `POLL_INTERVAL` | `1m` | Time between polls, Go duration, minimum `30s` |
| `SHOWTIMES_URL` | the site's `get_data2` feed | Showtimes feed; point it at a local server to try the bot offline |
| `SITE_URL` | `https://primecinemas.com.bo` | Public site, for the link in the notification |
| `NTFY_TEST_TOPIC` | empty | ntfy topic used only by the integration test; the test fails when it is empty |
| `NTFY_SERVER` | `https://ntfy.sh` | ntfy server; use your self-hosted one if any |
| `NTFY_TOKEN` | empty | Bearer token, for a protected ntfy topic |
| `STATE_FILE` | `state.json` | Where the notification state is kept |

The showtimes feed is public: the bot needs no cinema account and sends no credentials. The optional bot account on the site is only for opening `/ecommerce/` in a browser.

## Build a static binary for a server

The bot uses only Go's standard library, so one static binary is enough:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o cinema-bot ./cmd/cinema-bot
```

Copy the `cinema-bot` file to the server and run it with `-dates`. No Docker image is needed.

## Run the bot and connect the phone

- Start the bot: [`docs/user/how-to/run-the-bot.md`](docs/user/how-to/run-the-bot.md).
- Subscribe the ntfy app to the topic: [`docs/user/how-to/subscribe-on-phone.md`](docs/user/how-to/subscribe-on-phone.md).
- Run the live check: [`docs/user/how-to/run-live-check.md`](docs/user/how-to/run-live-check.md).

ntfy works with the public server `https://ntfy.sh`; you do not run anything on your own server. The bot publishes to `https://ntfy.sh/<topic>` and the app on the phone receives it. A public topic is just a name: anyone who knows it can read or publish to it. The topic is built into the binary, so keep the repository private.

## Agents and contributors

- Start with [`AGENTS.md`](AGENTS.md); it points to the workflow and everything else.
- Documentation lives under `docs/`, organized as described in `guidelines/documentation.md`.
