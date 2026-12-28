# Run the bot on your machine or server

> For the project owner. Steps to build the bot, start it with the dates to watch, and read its logs.

1. Install Go 1.27 or newer on the machine where you build. Check it with `go version`.
2. Go to the repository folder.
3. Build the bot:
   ```sh
   go build -o cinema-bot ./cmd/cinema-bot
   ```
   The code uses the standard library only, so the binary is static. To build for a Linux server from another OS or CPU, set `CGO_ENABLED=0`, `GOOS` and `GOARCH`:
   ```sh
   CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o cinema-bot ./cmd/cinema-bot
   ```
   Copy that one file to the server. No container is needed.
4. Start the bot with the date or dates to watch, in `YYYY-MM-DD` form:
   ```sh
   ./cinema-bot -dates 2026-12-31
   ```
   For several dates, separate them with a comma or repeat the flag:
   ```sh
   ./cinema-bot -dates 2026-12-31,2027-01-01
   ./cinema-bot -dates 2026-12-31 -dates 2027-01-01
   ```
5. The first log line prints the topic and the dates it watches:
   ```
   level=INFO msg=watching dates=[2026-12-31] topic=<topic> interval=1m0s ...
   ```
   Every log line starts with a date and time.
6. Each poll prints one line per watched date with `rows`, `matches` and `on_sale`. When a date goes on sale, it prints `notified` and sends the push to ntfy.
7. Stop the bot with Ctrl+C.

The ntfy topic is built into the binary. You only need environment variables for the options you want to change: `POLL_INTERVAL`, `NTFY_SERVER`, `NTFY_TOKEN`, `STATE_FILE`, `SHOWTIMES_URL`, `SITE_URL`. Put them in the shell or in a service unit.

If a poll fails, the bot logs `poll failed` and retries on the next cycle. If the dates or the configuration are wrong, the bot stops and lists every problem.
