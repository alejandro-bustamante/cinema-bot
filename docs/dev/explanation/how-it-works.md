# How the bot works today

> For a developer picking up the code. The target architecture is in `guidelines/architecture.md`; this page describes what exists now.

## One poll

`main` runs `poll` once at start and then every `POLL_INTERVAL`.

1. `primecinemas.Client.Showtimes` posts the account credentials to `/wp-login.php` and keeps the session cookie in memory. It then sends one `GET` to `/wp-admin/admin-ajax.php?action=datatables_tickets` with a DataTables server-side query and keeps only the response's `data` array.
2. Each row is flattened into plain text (`primecinemas.CleanText`): tags removed, entities unescaped, nested values joined. The bot does not depend on a column order, because the site's schema is undocumented.
3. `watch.Evaluate` counts the rows that contain the target date and decides whether to notify. The rule is "on sale now, not on sale in the previous poll". The previous poll comes from the state file.
4. If the decision is to notify, `notify.Ntfy.Send` posts the message to `<NTFY_SERVER>/<NTFY_TOPIC>`. The state is saved only after a successful send, so a failed push is retried on the next poll.
5. Any error logs one line at `Error` and the loop continues.

The date check accepts `31/12/2026`, `31/12/26`, `2026-12-31`, `31-12-2026`, `31.12.2026`, `31 de diciembre`, `diciembre 31`.

## State file

`STATE_FILE` (default `state.json`) holds one entry per target date: `on_sale`, `count`, `notified_at`. Deleting it only risks one repeated notification.

## Trying it without the live site

`PRIMECINEMAS_BASE_URL` and `NTFY_SERVER` are plain URLs, so both sides can point at local servers. The tests in `internal/primecinemas` and `internal/notify` show the two minimum shapes: a login endpoint that sets a `wordpress_logged_in_*` cookie plus a JSON `data` array, and any endpoint that accepts a `POST` with a `Title` header.

## Known limits

The client is verified against test servers only. The bot account does not exist yet, so the live row layout and whether the endpoint returns every movie without extra parameters are unconfirmed. The first live run is the check.
