Infrastructure (test helper): `dbtest` owns how integration tests reach a real database.

## Must not

- Let a test open `DATABASE_URL` itself: every test builds its pool from `DatabaseURL(t)`, which gives each package its own schema, so a package never sees another's rows.
