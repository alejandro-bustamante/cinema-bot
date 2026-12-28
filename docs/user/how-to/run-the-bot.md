# Run the bot on your machine

> For the project owner. Steps to start the bot from the repository and read its logs.

1. Install Go 1.27 or newer. Check it with `go version`.
2. Go to the repository folder.
3. Create your `.env` from the example:
   ```sh
   cp .env.example .env
   ```
4. Edit `.env` and set at least:
   - `TARGET_DATE`: the day to watch, in `YYYY-MM-DD` form.
   - `NTFY_TOPIC`: the topic name for the phone. A short random string is enough, for example 10 lowercase letters and digits. Keep it only in `.env`.
5. Load `.env` into the shell and start the bot:
   ```sh
   set -a; . ./.env; set +a
   go run ./cmd/cinema-bot
   ```
   The bot reads variables from the process environment. It does not parse `.env` by itself.
6. Watch the logs. Each poll prints one line with `rows`, `matches` and `on_sale`. When the target date goes on sale, it prints `notified` and sends the push to ntfy.
7. Stop the bot with Ctrl+C.

If a poll fails, the bot logs `poll failed` and retries on the next cycle. If the configuration is wrong, the bot stops and lists every missing or invalid variable.
