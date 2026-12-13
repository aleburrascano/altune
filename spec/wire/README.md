`spec/wire/usage.json` lists the response fields a client that consumes the route does not use, each with the reason.

## Shape

An entry exists only where a gap is real: `"Schema.field": {"absent": {"<client>": "<why>"}}`, one why for each consuming client that does not use the field, the same shape as `absent` in `spec/features`. A client is `web`, `ios` or `overseer`. A field every consuming client uses has no entry, and neither does a field of a route no client consumes: `spec/features` says who consumes which route (its `code` and `absent`), and `scripts/wire/README.md` says how.

`spec/wire/readers.json` names the hand-written web types that carry a family of schemas the shared stream code reads as one (`"ServerFrame": "*Frame"`); `scripts/wire/README.md` says what it means. It holds no reasons and no gaps.

## Rules

`node scripts/wire/usage.mjs` (the `wire-usage` check) fails on:

- a client that consumes a route returning the field, does not use it and does not declare it absent;
- an entry for a field the spec no longer has, for a field no client consumes, or for a client that consumes no route returning it;
- an absent declaration for a field the client does use (stale);
- a field absent on every client that consumes it: the server should stop sending it;
- an empty entry, or a why that is a placeholder: under 15 characters, or only words such as todo, tbd or later.

What "used" means for each client is in `scripts/wire/README.md`.

## Must not

- Declare a client absent without saying why that client does not need the field.
- Keep an entry for a field the server stopped sending.
