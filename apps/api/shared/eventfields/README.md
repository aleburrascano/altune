Contracts: `eventfields` holds a client event's payload to the field declarations of `spec/events/catalog.json`.

`specs.generated.go` is written from the catalog by `node scripts/spec/genspec.mjs`; `Check(event, payload)` returns an error naming the first declared field that has the wrong type or is out of bounds. The monitoring and search modules both call it, so a rule lives once.

`CheckStrict(event, payload, skip...)` also refuses an undeclared key, the implicit ids and an event with no declaration; only the signed-out endpoint calls it.

## Must not

- Refuse a field the catalog does not declare in `Check`: old builds still send them, and they are stored until `apps/expo` is deleted.
- Refuse a null or an event with no declaration in `Check`: a legacy event has none, and a field that is not required may be null.
- Edit `specs.generated.go` by hand: the next generation overwrites it.
