`auth` decides which bearer tokens are valid and which user each one names.

## Must not

- Own a table: the identity store is GoTrue's, and `auth` only verifies its tokens.
