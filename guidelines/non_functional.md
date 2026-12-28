# Non-functional requirements

> The qualities the system must meet beyond what it does — performance, security, compliance, availability and the like, stated as targets and rules the code must respect. It does not say how they are achieved (`architecture.md`, `code_style.md`) nor how testing works in general (`testing.md`). It exists only if such requirements matter to the project, and only the categories that matter appear in it.

## Availability

The bot must survive weeks of unattended running on a home server, including network outages, a reboot and a change in the feed's address. One failed cycle never ends the process; a service manager restarts the binary on a crash. A missed notification is the only real failure, so an unreadable date or endpoint is logged at `Error`, not `Info`.

## Politeness towards the site

At most one poll per 30 seconds, one HTTP request per poll, and a client timeout of 30 seconds. No concurrency against the site. The bot sends no credentials and keeps no session, so it cannot lock or disturb an account.

## Security

The ntfy token, when used, reaches the process only through the environment. Logs never contain a token. The ntfy topic is public and built into the binary. The bot holds no cinema credentials and never writes to the site.

## Observability

Structured logs through `log/slog` on stdout with a date and time on every line: one startup line with the watched dates and the topic; one line per poll per target date with the outcome, the row count and the date; one line per notification. Enough for the process output to answer "is it alive and what did it see?".

## Cost

Zero recurring cost: one ntfy topic on the public server and an existing home server. No cloud resources.
