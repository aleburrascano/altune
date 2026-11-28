Infrastructure: `database` owns how we talk to Postgres.

## Must not

- Count a caller's cancel, a constraint violation or a bug as transient: `IsTransient` means the database is unavailable right now, so a retry can help.
