Infrastructure (test helper): `dbtest` owns how integration tests reach a real database and how any test reads the process environment: `Getenv` for a value a test set or a live-run switch, `PrependPath` for a directory of fake binaries.

## Must not

- Let a test open `DATABASE_URL` itself: every test builds its pool from `DatabaseURL(t)`, which gives each package its own schema, so a package never sees another's rows.
