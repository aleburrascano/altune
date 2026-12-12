Infrastructure (repo tooling): `collabcheck` owns the type-aware check that fails a nil-checked collaborator and an option func (one returning `func(*T)`, or a `With*` builder) with an interface or func parameter, run by `cmd/collabcheck` from the collabcheck check of go-api.

## Must not

- Keep an ignore list: a hit is fixed with a required constructor parameter, so the count only goes to zero.
