`spec/wire/usage.json` is the one list of what each client does with every response field the server sends.

## Shape

One key per response field of `apps/api/openapi.json`, `Schema.field` (the schemas reachable from a response, `scripts/wire/README.md`). The value is `{}` when web, expo and ios all use the field, or `{"absent": {"<client>": "<why>"}}` for each client that does not, the same shape as `absent` in `spec/features`. A client is `web`, `expo` or `ios`.

## Rules

`node scripts/wire/usage.mjs` (the `wire-usage` check) fails on:

- a field with no entry, or an entry for a field the spec no longer has;
- a client that does not use a field and does not declare it absent;
- an absent declaration for a field the client does use (stale);
- a field absent on every client: the server should stop sending it;
- a why that is a placeholder: under 15 characters, or only words such as todo, tbd or later.

What "used" means for each client is in `scripts/wire/README.md`.

## Must not

- Declare a client absent without saying why that client does not need the field.
- Keep an entry for a field the server stopped sending.
