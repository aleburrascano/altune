Infrastructure: `database` owns how we talk to Postgres.

## Must not

- Begin a transaction by hand or read `DATABASE_URL` outside `database`, `config` and `dbtest`: run writes through `InTx`, which rolls back on error and on panic, and take a test transaction from `dbtest.TxOn`. The strict lint config bans it.
- Count a caller's cancel, a constraint violation or a bug as transient: `IsTransient` means the database is unavailable right now, so a retry can help.
