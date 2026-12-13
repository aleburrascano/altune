`spec/wire/usage.json` lists the response fields a client that consumes the route does not use, each with the reason or the issue that will settle it.

## Shape

An entry exists only where a gap is real: `"Schema.field": {...}` holding one or more of these, and no other:

- `"absent": {"<client>": "<why>"}`: the client does not need the field, and says why (the same shape as `absent` in `spec/features`).
- `"pending": {"<client>": "#<n>"}`: the client will use it, tracked by issue n. Stale once the client uses it.
- `"retire": "#<n>"`: the server will stop sending the field, tracked by issue n. It covers every client; stale once any consumer uses the field.
- `"keep": "<why>"`: an outside standard expects the field (for example RFC 9457). It covers every client; stale once any consumer uses the field.

`absent` and `pending` may mix per client (pending for ios, absent for web) but not for the same client. `retire` and `keep` stand alone. A client is `web`, `ios` or `overseer`. A field every consuming client uses has no entry, and neither does a field of a route no client consumes: `spec/features` says who consumes which route (its `code` and `absent`), and `scripts/wire/README.md` says how.

`spec/wire/readers.json` names the hand-written web types (and, under `ios`, the hand-written Swift `Decodable` structs) that carry a family of schemas the shared stream code reads as one (`"ServerFrame": "*Frame"`); `scripts/wire/README.md` says what it means. It holds no reasons and no gaps.

## Rules

`node scripts/wire/usage.mjs` (the `wire-usage` check) fails on:

- a client that consumes a route returning the field, does not use it and has no `absent` or `pending` for it, and the field has no `retire` or `keep`;
- an entry for a field the spec no longer has, for a field no client consumes, or for a client that consumes no route returning it;
- an `absent`, `pending`, `retire` or `keep` for a field a covered client does use (stale);
- a field absent on every client that consumes it: say `retire` or `keep` instead;
- an empty entry, a `pending` or `retire` that is not `#<digits>`, or an `absent` or `keep` why that is a placeholder: under 15 characters, or only words such as todo, tbd or later.

What "used" means for each client is in `scripts/wire/README.md`.

## Must not

- Declare a client absent without saying why that client does not need the field.
- Keep an entry for a field the server stopped sending.
