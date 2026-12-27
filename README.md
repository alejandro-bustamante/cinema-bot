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
| `PRIMECINEMAS_USER` | required | Bot account user name |
| `PRIMECINEMAS_PASSWORD` | required | Bot account password |
| `PRIMECINEMAS_BASE_URL` | `https://primecinemas.com.bo` | Site base URL |
| `NTFY_TOPIC` | required | ntfy topic to publish to |
| `NTFY_SERVER` | `https://ntfy.sh` | ntfy server; use your self-hosted one if any |
| `NTFY_TOKEN` | empty | Bearer token, for a protected ntfy topic |
| `STATE_FILE` | `state.json` | Where the notification state is kept |

Install the ntfy app on the phone, subscribe to the same topic, and the bot will push to it. A public topic is guessable: use a long random string, or set `NTFY_TOKEN` for a protected topic.

> **PENDING (owner):** the bot account on primecinemas.com.bo does not exist yet. Until it does, the site client is verified only against test servers, never the live site.

## Docker

Not packaged yet. The image is added once the bot works against the live site.

## Agents and contributors

- Start with [`AGENTS.md`](AGENTS.md); it points to the workflow and everything else.
- Documentation lives under `docs/`, organized as described in `guidelines/documentation.md`.
