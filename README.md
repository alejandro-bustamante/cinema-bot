# cinema-bot

Watches the Prime Cinemas Bolivia site and sends a phone notification when showtimes for a chosen date go on sale. The brief — what it is, who it is for, scope, non-goals and success criteria — is in [`AGENTS.md`](AGENTS.md).

## Getting started

Requirements: Go 1.27 or newer. No third-party packages.

```sh
go build ./...
go test ./...
go vet ./...
go run ./cmd/cinema-bot
```

Configuration is read from the environment (an untracked `.env` file works too when loaded by your shell or container):

| Variable | Default | Meaning |
|---|---|---|
| `TARGET_DATE` | required | Date to watch, `YYYY-MM-DD` |
| `POLL_INTERVAL` | `1m` | Time between polls, Go duration, minimum `30s` |
| `SHOWTIMES_URL` | the site's `get_data2` feed | Showtimes feed; point it at a local server to try the bot offline |
| `SITE_URL` | `https://primecinemas.com.bo` | Public site, for the link in the notification |
| `NTFY_TOPIC` | required | ntfy topic to publish to |
| `NTFY_SERVER` | `https://ntfy.sh` | ntfy server; use your self-hosted one if any |
| `NTFY_TOKEN` | empty | Bearer token, for a protected ntfy topic |
| `STATE_FILE` | `state.json` | Where the notification state is kept |

The showtimes feed is public: the bot needs no cinema account and sends no credentials. The optional bot account on the site is only for opening `/ecommerce/` in a browser.

## Run the bot locally

The bot reads the variables from the process environment. It does not parse `.env` by itself, so load it into the shell first:

```sh
set -a; . ./.env; set +a
go run ./cmd/cinema-bot
```

Copy `.env.example` to `.env` and fill in the values. `.env` is untracked and must contain at least `TARGET_DATE` and `NTFY_TOPIC`. A poll logs one line with `rows`, `matches` and `on_sale`; when the target date goes on sale the log shows `notified` and the phone gets the push. Stop the bot with Ctrl+C.

## Phone notifications

ntfy works with the public server `https://ntfy.sh`; you do not run anything on your own server. The bot publishes to `https://ntfy.sh/<NTFY_TOPIC>` and the app on the phone receives it.

1. Install the ntfy app (Play Store, F-Droid or App Store).
2. Open the app and add the topic from `NTFY_TOPIC` in your `.env` (example in this repo used a random 10-character string).
3. Subscribe and wait for the notification; no account is needed for a public topic.

A public topic is just a name: anyone who knows it can read or publish to it. Keep the topic only in the untracked `.env`. For a protected topic on ntfy.sh you need a paid ntfy account and must set `NTFY_TOKEN`. On iOS, push delivery can be slower than on Android.

## Docker

Not packaged yet. The image is added once the bot works against the live site.

## Agents and contributors

- Start with [`AGENTS.md`](AGENTS.md); it points to the workflow and everything else.
- Documentation lives under `docs/`, organized as described in `guidelines/documentation.md`.
