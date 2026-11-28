Infrastructure (repo tooling): `collabcheck` owns the type-aware check that fails a nil-checked or `With*`-injected collaborator, run by `cmd/collabcheck` from `scripts/precheck.sh`.

## Must not

- Keep an ignore list: a hit is fixed with a required constructor parameter, so the count only goes to zero.
