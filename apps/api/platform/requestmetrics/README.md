`requestmetrics` measures each request per route.

It keeps each request twice: in a live latency snapshot per route, which monitoring reads through `app/internal/adapters/monitoringfromrequestmetrics`, and in hourly outcome rows per method and route, which a flush writes into `route_outcomes` each minute and once more at shutdown, for the SLOs. How the rows are keyed, capped and stored is the decision this module hides, behind `ports.OutcomeStore`.

## Must not

- Let client text grow the rows: an hour keeps 256 rows (the `any authenticated` row is always kept), a route 16 status reasons and 32 reasons in all, and the rest folds into `overflow` and `other`, a restored batch too. A method outside the nine standard ones is `_OTHER`, and a row name over 200 characters is `overflow`, so no client can fill the table or break its check. The live snapshot names 256 routes too, beside `unmatched` and `overflow`, and counts every later route under `overflow`, so a caller of `/observe/latency` reads at most 258 routes.
- Write a count into an hour it did not happen in: each count keeps the hour it was recorded in, through a failed flush too, so the SLO windows read it on time.
- Lose a count to an outage of up to 38 hours: a failed flush gives its rows back, so each count is written at least once, and a write that times out after Postgres committed is written twice. The ledger keeps at most 38 hours (9804 rows, about 3 MB), so a longer outage drops the oldest hour, and the next flush says how many rows of which hours it dropped, with `ErrOutcomesDropped`.
- Retry what the store refuses: the store tells an outage, a refused count (one past the range of a bigint is refused, not clamped) and an unreadable row apart, and a refused batch is dropped, since it would fail the same way every minute.
- Hand the store more than it can write in one call, or leave rows behind at shutdown: the 38 hours the ledger keeps are at most 9804 rows, inside the 10000 one call writes, so each flush, and the last one at shutdown, takes all of them.
