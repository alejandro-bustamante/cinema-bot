# Run the live check against the cinema site

> For the project owner. How to run the opt-in integration test that asks for a date, checks the real showtimes feed and sends the notification to ntfy.

The integration test is excluded from `go test ./...`. It needs the `integration` tag, a network connection, an ntfy test topic and a person at the keyboard.

The test uses `NTFY_TEST_TOPIC` from the environment. It is a separate topic from the bot's built-in topic, so test pushes never mix with real ones. A random 10-character name is enough. Keep it in the untracked `.env`. The test uses `NTFY_SERVER` and `NTFY_TOKEN` when they are set.

1. Load `.env` into the shell and run the test with `-count=1`:
   ```sh
   set -a; . ./.env; set +a
   go test -count=1 -tags integration ./cmd/cinema-bot -run TestLiveShowtimes -v
   ```
   `-count=1` turns off the Go test cache. Use it every time you check a different date, because the test prompts for input and the cached result would skip the prompt.
2. The test prints the test topic at the top, before it asks for anything:
   ```
   Test topic: <your NTFY_TEST_TOPIC>
   Subscribe in the ntfy app (server https://ntfy.sh) before you enter the date.
   ```
   Open the ntfy app on the phone now and subscribe to that topic. See [`subscribe-on-phone.md`](subscribe-on-phone.md); use the test topic instead of the bot's topic.
3. Enter the date at `Date to check (YYYY-MM-DD):` and press Enter. An invalid date asks again.
4. The test sends one request to the real showtimes feed. Then it prints one of these results:
   - when the date has showtimes: the notification title and body, and a line saying it was sent to the test topic. The phone must show the push;
   - `No showtimes found for <date>` when the date has no showtimes. No notification is sent;
   - an error and a failed test when the feed cannot be read or ntfy rejects the push.
5. The test never writes the state file.
