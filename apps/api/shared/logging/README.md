Infrastructure: `logging` owns how logs are formatted, keyed, redacted and kept in a ring buffer.

## Must not

- Attach `user_id` by hand where work starts for another user: bind it once with `ContextWithSubjectUser`, so every line of that work carries it.
- Make or replace a correlation id where a journey does not start: `correlation.Parse` and `correlation.New` (`shared/correlation`) are the only sources, and `_rules/correlation.rules` fails any other, because a second id splits one journey in two.
