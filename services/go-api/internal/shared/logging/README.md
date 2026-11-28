Infrastructure: `logging` owns how logs are formatted, keyed, redacted and kept in a ring buffer.

## Must not

- Attach `user_id` by hand where work starts for another user: bind it once with `ContextWithSubjectUser`, so every line of that work carries it.
