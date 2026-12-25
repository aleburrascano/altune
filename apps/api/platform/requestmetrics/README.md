`requestmetrics` measures each request per route.

It keeps each request twice: in a live latency snapshot per route, which monitoring reads through `app/internal/adapters/monitoringfromrequestmetrics`, and in hourly outcome rows per method and route, which a flush the app schedules writes into `route_outcomes`, and once more at shutdown, for the SLOs. How the rows are capped and stored is the decision this module hides, behind `ports.OutcomeStore`; callers name a row through `RowName`.

## Must not

- Let client text grow the rows: an hour keeps a capped number of rows (the `any authenticated` row is always kept), and a row a capped number of reasons, with fewer of them status reasons, and the rest folds into `overflow` and `other`, a restored batch too. A method outside the standard ones is `_OTHER`, and a row name past its cap is `overflow`, so no client can fill the table or break its check. The live snapshot names as many routes as an hour keeps rows, beside `unmatched` and `overflow`, and counts every later route under `overflow`, so a caller of `/observe/latency` reads a capped number of routes.
- Write a count into an hour it did not happen in: each count keeps the hour it was recorded in, through a failed flush too, so the SLO windows read it on time.
- Lose a count to an outage shorter than the hours the ledger keeps: a failed flush gives its rows back, so each count is written at least once, and a write that times out after Postgres committed is written twice. The ledger keeps a capped number of hours, so a longer outage drops the oldest hour, and the next flush says how many rows of which hours it dropped, with `ErrOutcomesDropped`.
- Retry what the store refuses: the store tells an outage, a refused count (one past the range of a bigint is refused, not clamped) and an unreadable row apart, and a refused batch is dropped, since it would fail the same way at every flush.
- Hand the store more than it can write in one call, or leave rows behind at shutdown: the hours the ledger keeps hold no more rows than one call writes, so each flush, and the last one at shutdown, takes all of them.
