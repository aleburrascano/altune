Infrastructure (repo tooling): `collabcheck` owns the type-aware check that fails a nil-checked collaborator and an option func (one returning `func(*T)`, or a `With*` builder) with an interface or func parameter, run by `cmd/collabcheck` from the collabcheck check of go-api.

## Must not

- Run through the framework's own package loader (`singlechecker`): it type-checks packages in parallel from source and races on shared `go/types` values. The tool runs only as `go vet -vettool`, one package from export data per process.
- Keep an ignore list: a hit is fixed with a required constructor parameter, so the count only goes to zero.
